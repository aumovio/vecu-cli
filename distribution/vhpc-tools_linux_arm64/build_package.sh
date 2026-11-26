#!/bin/bash

set -eux

# get the folder of this script
cd "$(dirname "$0")";
script_dir=$(pwd)

version=$("$script_dir/../../bin/linux_amd64/vecu" version --client | cut -d':' -f2 | xargs)
zip_file_versioned=vecu-tools-"$version"_linux_arm64.zip

temp_folder=$script_dir/temp
out_folder=$script_dir/vecu-tools

devspace_url=https://github.com/devspace-sh/devspace/releases/download/v6.3.21/devspace-linux-arm64

# check if build with go was done
if [ ! -f "$script_dir/../../bin/linux_arm64/vecu" ]; then
    echo "Error: '$script_dir/../../bin/linux_arm64/vecu' binary does not exist. Please run make build-cross first."
    exit 1
fi

# clean $out_folder if exists
if [ -d "$out_folder" ]; then
    echo Cleaning $out_folder
    rm -rf $out_folder
fi

mkdir -p $temp_folder
mkdir -p $out_folder/bin

cp activate $out_folder/
cp install.sh $out_folder/
echo "$version" > "$out_folder/version.txt"
cp ../../NOTICES $out_folder/
cp ../../LICENSE $out_folder/

curl --fail -L $devspace_url -o $out_folder/bin/vecu-devspace
chmod +x $out_folder/bin/vecu-devspace

cp $script_dir/../../bin/linux_arm64/vecu $out_folder/bin/

cp $script_dir/../README.txt $out_folder/

rm -rf $temp_folder

zip -r $zip_file_versioned vecu-tools
