#!/usr/bin/env python3
"""Copy application licenses even when optional runtime bundling is disabled."""
import argparse
from pathlib import Path
import shutil


def copy_application_notices(destination):
    repo = Path(__file__).resolve().parents[1]
    destination = Path(destination)
    destination.mkdir(parents=True, exist_ok=True)
    shutil.copy2(repo / 'build/runtime/THIRD-PARTY-NOTICES.md', destination / 'THIRD-PARTY-NOTICES.md')
    shutil.copytree(repo / 'build/application-licenses', destination / 'application-licenses', dirs_exist_ok=True)


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('destination', type=Path)
    copy_application_notices(parser.parse_args().destination)
