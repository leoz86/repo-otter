# The NSIS compiler that makes the Windows installer.
#
# The makensis of Homebrew (NSIS 3.13) throws std::bad_alloc on macOS 27
# with arm64, so the compiler of the container is used instead. It is the
# same compiler NSIS ships for Linux, and it writes the same installer.
FROM debian:stable

RUN apt-get update -qq \
  && apt-get install -y -qq nsis \
  && rm -rf /var/lib/apt/lists/*
