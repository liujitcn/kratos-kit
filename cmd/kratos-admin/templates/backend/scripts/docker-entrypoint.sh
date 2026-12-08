#!/bin/sh
set -eu

data_directory="${KRATOS_DATA_DIRECTORY:-/app/data}"
mkdir -p "$data_directory"

exec "$@"
