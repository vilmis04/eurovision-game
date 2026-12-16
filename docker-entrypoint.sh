#!/bin/sh
set -eu

./app migrate --force
exec ./app "$@"
