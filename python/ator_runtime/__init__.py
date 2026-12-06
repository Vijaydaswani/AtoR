"""Python distribution wrapper for the AToR native CLI."""

import os
from importlib.metadata import PackageNotFoundError, version as distribution_version

try:
    __version__ = distribution_version("ator")
except PackageNotFoundError:
    __version__ = os.environ.get("ATOR_VERSION", "0.1.3")
