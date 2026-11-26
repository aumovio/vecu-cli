#!/bin/bash

set -eux

# get the folder of this script
cd "$(dirname "$0")";
script_dir=$(pwd)

out_folder=$script_dir/vecu-tools
version=$("$script_dir/../../bin/linux_amd64/vecu" version --client | cut -d':' -f2 | xargs)
zip_file_versioned=vecu-tools-"$version"_linux_arm64.zip
zip_file_generic=vecu-tools_linux_arm64.zip
artifactory_url="https://eu.artifactory.automotive.cloud/artifactory/heat_hpc_refint_generic_l/portable-apps/"

# check if 'vecu-tools' package were already generated
if [ ! -f "$zip_file_versioned" ]; then
  echo "Error: File '$zip_file_versioned' does not exist. Please run 'make package' first."
  exit 1
fi

# cleanup $zip_file_generic and $zip_file_versioned if exist
if [ -f "$zip_file_generic" ]; then
  echo Cleaning $zip_file_generic
  rm -rf $zip_file_generic
fi

if [[ $version == unreleased* ]]; then
  echo Refusing to publish unreleased version
  exit 1
fi

cp "$zip_file_versioned" "$zip_file_generic"

curl --netrc --silent -T "$zip_file_versioned" "$artifactory_url"
curl --netrc --silent -T "$zip_file_generic" "$artifactory_url"
