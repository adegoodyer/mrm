# VHS plus what demo.sh needs to build the demo fleet (task docs:demo).
FROM ghcr.io/charmbracelet/vhs:v2.0.0
RUN apt-get update \
  && apt-get install -y --no-install-recommends git python3 \
  && rm -rf /var/lib/apt/lists/*
