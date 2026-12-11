#!/usr/bin/env python3
"""统一升级根项目和 Backend 版本并推送 tag。"""

from __future__ import annotations

import argparse
import re
import subprocess
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
PROJECT_VERSION_FILE = ROOT / "backend/internal/const/app.go"
TAG_RE = re.compile(r"^v(\d+)\.(\d+)\.(\d+)$")
PROJECT_VERSION_RE = re.compile(r'(?m)^(\s*Version\s*=\s*")[^"]+("\s*)$')


def run(cmd: list[str], *, cwd: Path = ROOT, check: bool = True) -> str:
    """执行命令并返回标准输出。"""
    result = subprocess.run(cmd, cwd=cwd, capture_output=True, text=True)
    if check and result.returncode != 0:
        detail = result.stderr.strip() or result.stdout.strip()
        raise RuntimeError(f"命令执行失败: {' '.join(cmd)}\n{detail}")
    return result.stdout.strip()


def run_stream(cmd: list[str], *, cwd: Path = ROOT) -> None:
    """执行命令并直接转发输出。"""
    result = subprocess.run(cmd, cwd=cwd)
    if result.returncode != 0:
        raise RuntimeError(f"命令执行失败: {' '.join(cmd)}")


def parse_version(value: str) -> tuple[int, int, int]:
    """解析 vX.Y.Z 格式的版本。"""
    raw = value.strip()
    if raw.startswith("v"):
        raw = raw[1:]
    match = TAG_RE.fullmatch(f"v{raw}")
    if not match:
        raise RuntimeError(f"非法版本号: {value}，应为 X.Y.Z 或 vX.Y.Z")
    return tuple(int(part) for part in match.groups())


def version_text(version: tuple[int, int, int]) -> str:
    """格式化版本号。"""
    return ".".join(str(part) for part in version)


def tag_text(version: tuple[int, int, int]) -> str:
    """格式化根目录 tag。"""
    return f"v{version_text(version)}"


def detect_remote_branch() -> str:
    """读取 origin 默认分支名称。"""
    remote_head = run(
        ["git", "symbolic-ref", "--quiet", "--short", "refs/remotes/origin/HEAD"],
        check=False,
    )
    if remote_head.startswith("origin/"):
        return remote_head.split("/", 1)[1]
    if remote_head:
        return remote_head

    symref = run(["git", "ls-remote", "--symref", "origin", "HEAD"], check=False)
    for line in symref.splitlines():
        if line.startswith("ref: refs/heads/") and line.endswith("\tHEAD"):
            return line.removeprefix("ref: refs/heads/").removesuffix("\tHEAD")
    return "main"


def fetch_remote(branch: str) -> None:
    """刷新远程分支和 tag。"""
    run(["git", "fetch", "origin", branch, "--tags", "--prune"])


def ensure_release_branch(branch: str) -> str:
    """确保当前分支是远程默认分支且已同步。"""
    current = run(["git", "branch", "--show-current"])
    if current != branch:
        raise RuntimeError(f"发布必须在远程默认分支 {branch} 上执行，当前分支为 {current or '<detached>'}")

    remote_ref = f"refs/remotes/origin/{branch}"
    remote_head = run(["git", "rev-parse", "--verify", remote_ref], check=False)
    if not remote_head:
        raise RuntimeError(f"远程分支不存在: origin/{branch}")
    local_head = run(["git", "rev-parse", "HEAD"])
    if local_head != remote_head:
        raise RuntimeError("当前分支未与 origin 同步，请先提交并推送代码后再发布")
    return remote_ref


def latest_tag(prefix: str) -> tuple[tuple[int, int, int], str] | None:
    """读取指定前缀下最大的语义化版本 tag。"""
    tags = run(["git", "tag", "--list", f"{prefix}v*"]).splitlines()
    parsed: list[tuple[tuple[int, int, int], str]] = []
    for tag in tags:
        if not tag.startswith(prefix):
            continue
        raw = tag[len(prefix) :]
        if not TAG_RE.fullmatch(raw):
            continue
        parsed.append((parse_version(raw), tag))
    if not parsed:
        return None
    parsed.sort(key=lambda item: item[0], reverse=True)
    return parsed[0]


def next_version(latest: tuple[int, int, int] | None) -> tuple[int, int, int]:
    """计算下一个 patch 版本。"""
    if latest is None:
        return 0, 0, 1
    major, minor, patch = latest
    patch += 1
    if patch >= 100:
        minor += 1
        patch = 0
    if minor >= 100:
        major += 1
        minor = 0
    return major, minor, patch


def resolve_version(requested: str | None) -> tuple[int, int, int]:
    """解析显式版本，未指定时按根目录最新 tag 自动递增。"""
    if requested:
        return parse_version(requested)

    root_latest = latest_tag("")
    backend_latest = latest_tag("backend/")
    if root_latest and backend_latest and root_latest[0] != backend_latest[0]:
        raise RuntimeError(
            f"根目录与 backend 最新 tag 不一致: {root_latest[1]} / {backend_latest[1]}，请显式指定 VERSION 修复版本线"
        )
    latest = root_latest[0] if root_latest else backend_latest[0] if backend_latest else None
    return next_version(latest)


def tag_exists_locally(tag: str) -> bool:
    """判断本地 tag 是否存在。"""
    return bool(run(["git", "rev-parse", "--verify", f"refs/tags/{tag}"], check=False))


def tag_exists_remotely(tag: str) -> bool:
    """判断远程 tag 是否存在。"""
    return subprocess.run(
        ["git", "ls-remote", "--exit-code", "--tags", "origin", f"refs/tags/{tag}"],
        cwd=ROOT,
        capture_output=True,
        text=True,
    ).returncode == 0


def tag_commit(tag: str) -> str:
    """读取 tag 指向的提交。"""
    return run(["git", "rev-list", "-n", "1", tag], check=False)


def release_tags(version: tuple[int, int, int]) -> tuple[str, ...]:
    """生成根项目和 Backend 发布 tag。"""
    root_tag = tag_text(version)
    return root_tag, f"backend/{root_tag}"


def resolve_release_tags(version: tuple[int, int, int]) -> tuple[str, ...]:
    """生成本次发布需要推送的 tag。"""
    tags = release_tags(version)
    for tag in tags:
        if tag_exists_locally(tag) or tag_exists_remotely(tag):
            raise RuntimeError(f"tag 已存在，拒绝覆盖: {tag}")
    return tags


def release_version_at_head() -> tuple[int, int, int] | None:
    """工作区无改动且最新根 tag 指向 HEAD 时返回已发布版本。"""
    if run(["git", "status", "--porcelain"]):
        return None

    root_latest = latest_tag("")
    if root_latest is None:
        return None

    head = run(["git", "rev-parse", "HEAD"])
    if tag_commit(root_latest[1]) != head:
        return None

    for prefix in ("backend/",):
        component_latest = latest_tag(prefix)
        if component_latest and component_latest[0] > root_latest[0]:
            raise RuntimeError(
                f"{prefix.rstrip('/')} 最新 tag {component_latest[1]} 高于根目录 {root_latest[1]}，请先修复版本线"
            )
    return root_latest[0]


def update_project_version(version: tuple[int, int, int]) -> bool:
    """将后端服务版本更新为不带 v 前缀的发布版本。"""
    target = version_text(version)
    try:
        content = PROJECT_VERSION_FILE.read_text(encoding="utf-8")
    except OSError as err:
        raise RuntimeError(f"无法读取后端版本文件: {PROJECT_VERSION_FILE}: {err}") from err
    updated, count = PROJECT_VERSION_RE.subn(rf"\g<1>{target}\g<2>", content)
    if count != 1:
        raise RuntimeError(f"后端版本文件中应有且只有一个 Version 定义: {PROJECT_VERSION_FILE}")
    if updated == content:
        return False
    PROJECT_VERSION_FILE.write_text(updated, encoding="utf-8")
    return True


def commit_all_changes(version: tuple[int, int, int]) -> None:
    """提交版本更新以及工作区中的全部本地改动。"""
    status = run(["git", "status", "--porcelain"])
    if not status:
        return
    run(["git", "add", "-A"])
    run(["git", "commit", "-m", f"chore(release): 统一升级 v{version_text(version)}"])


def push_branch(branch: str) -> None:
    """推送版本提交到默认分支。"""
    run(["git", "push", "origin", branch])


def push_tag(tag: str) -> None:
    """创建并推送单个 tag。"""
    run(["git", "tag", tag])
    run(["git", "push", "origin", tag])
    print(f"已推送 tag: {tag}")


def ensure_release_tags(version: tuple[int, int, int], commit: str) -> None:
    """复用当前版本 tag，并补推中断时缺失的同版本 tag。"""
    for tag in release_tags(version):
        current = tag_commit(tag)
        if current and current != commit:
            raise RuntimeError(f"tag {tag} 已指向其他提交，拒绝覆盖")
        if not current:
            run(["git", "tag", tag, commit])
        if tag_exists_remotely(tag):
            print(f"已存在 tag: {tag}")
            continue
        run(["git", "push", "origin", tag])
        print(f"已补推 tag: {tag}")


def run_backend_tests() -> None:
    """发布前执行后端完整测试。"""
    run_stream(["go", "test", "./..."], cwd=ROOT / "backend")


def main() -> int:
    parser = argparse.ArgumentParser(description="统一发布根项目和 backend tag")
    parser.add_argument("--version", help="目标版本，支持 X.Y.Z 或 vX.Y.Z；不指定时自动递增")
    parser.add_argument("--dry-run", action="store_true", help="仅检查并打印目标，不修改文件、不提交、不推送")
    args = parser.parse_args()

    try:
        branch = detect_remote_branch()
        fetch_remote(branch)
        ensure_release_branch(branch)
        existing_version = release_version_at_head()
        if existing_version is not None:
            if args.version and parse_version(args.version) != existing_version:
                raise RuntimeError(
                    f"当前提交已发布为 {tag_text(existing_version)}，没有新改动，拒绝创建新版本 {args.version}"
                )
            commit = run(["git", "rev-parse", "HEAD"])
            print(f"当前提交已发布为 {tag_text(existing_version)}，不升级版本。")
            if args.dry_run:
                print("dry-run：未补推 tag。")
                return 0
            ensure_release_tags(existing_version, commit)
            return 0

        version = resolve_version(args.version)
        tags = resolve_release_tags(version)
        target = version_text(version)
        print(f"发布版本: {target}")
        print(f"发布顺序: 后端测试 -> 版本提交 -> 推送分支 -> {' -> '.join(tags)}")

        if args.dry_run:
            print("dry-run：未修改文件、未提交、未推送。")
            return 0

        update_project_version(version)
        run_backend_tests()
        commit_all_changes(version)
        push_branch(branch)
        for tag in tags:
            push_tag(tag)
        return 0
    except RuntimeError as err:
        print(str(err), file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
