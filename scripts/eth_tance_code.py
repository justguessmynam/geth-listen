#!/usr/bin/env python3
"""Run one geth static-node probe and stop it after the probe completion marker."""

import argparse
from pathlib import Path
import subprocess
import sys
import time

MARKER = "node probe complete"


def screen_command(screen_name, command):
    subprocess.run(["screen", "-S", screen_name, "-X", "stuff", command + "\n"], check=True)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--screen", required=True, help="existing GNU screen session")
    parser.add_argument("--log", required=True, help="geth log file to monitor")
    parser.add_argument("--command", required=True, help="geth command to send to the screen session")
    parser.add_argument("--poll", type=float, default=2.0, help="log polling interval in seconds")
    parser.add_argument("--timeout", type=float, default=0, help="overall timeout in seconds; zero means no timeout")
    args = parser.parse_args()

    logfile = Path(args.log).expanduser()
    offset = logfile.stat().st_size if logfile.exists() else 0
    screen_command(args.screen, args.command)
    print(f"Started probe in screen session {args.screen}; waiting for {MARKER!r}.", flush=True)
    started = time.monotonic()

    try:
        while True:
            if logfile.exists():
                with logfile.open("rb") as stream:
                    stream.seek(offset)
                    while line := stream.readline():
                        offset = stream.tell()
                        if MARKER.encode() in line:
                            screen_command(args.screen, "exit")
                            print("Static-node sweep and one-minute connection checks completed; stopping geth.")
                            return 0
            if args.timeout and time.monotonic() - started >= args.timeout:
                screen_command(args.screen, "exit")
                print("Probe timed out; sent exit to geth.", file=sys.stderr)
                return 1
            time.sleep(args.poll)
    except KeyboardInterrupt:
        screen_command(args.screen, "exit")
        print("Interrupted; sent exit to geth.", file=sys.stderr)
        return 130


if __name__ == "__main__":
    raise SystemExit(main())
