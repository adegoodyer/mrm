#!/bin/bash
# demo-ssh.sh <user@host> "git-upload-pack 'acme/<repo>.git'"
#
# Stands in for ssh while the demo is recorded (GIT_SSH_COMMAND): serves the
# demo fleet's bare remotes, so git@github.com:acme/... fetches with no network.
# The pause is about what a real fetch takes; without it the sync is over
# before it can be seen.
set -euo pipefail
repo=$(basename "${2//\'/}")
sleep "0.$((RANDOM % 6 + 3))"
exec git upload-pack "$MRM_DEMO/remotes/$repo"
