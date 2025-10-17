#!/bin/bash

# Make all shell scripts in the deployment directory executable
chmod +x *.sh

echo "Made all shell scripts executable."
echo
echo "Available scripts:"
ls -la *.sh