#!/bin/bash

# This script needs to run with git bash on windows

set -eux

# get the folder of this script
cd "$(dirname "$0")"; 
script_dir=$(pwd)

version=$("$script_dir/../../bin/linux_amd64/vecu" version --client | cut -d':' -f2 | xargs)
zip_file_versioned=vecu-tools-"$version"_windows.zip

temp_folder=$script_dir/temp
out_folder=$script_dir/vecu-tools

devspace_url=https://github.com/devspace-sh/devspace/releases/download/v6.3.21/devspace-windows-amd64.exe
vscode_url=https://update.code.visualstudio.com/1.96.0/win32-x64-archive/stable

remotessh_url=https://marketplace.visualstudio.com/_apis/public/gallery/publishers/ms-vscode-remote/vsextensions/remote-ssh/0.117.2025010915/vspackage
remotessh_filename=ms-vscode-remote.remote-ssh-0.117.2025010915.vsix

remotesshedit_url=https://marketplace.visualstudio.com/_apis/public/gallery/publishers/ms-vscode-remote/vsextensions/remote-ssh-edit/0.87.0/vspackage
remotesshedit_filename=ms-vscode-remote.remote-ssh-edit-0.87.0.vsix

remoteexplorer_url=https://marketplace.visualstudio.com/_apis/public/gallery/publishers/ms-vscode/vsextensions/remote-explorer/0.5.2025010909/vspackage
remoteexplorer_filename=ms-vscode.remote-explorer-0.5.2025010909.vsix

xpra_url=https://xpra.org/stable/windows/Xpra-Light-x86_64_6.4.4-r0.zip

mkdir -p $temp_folder
mkdir -p $out_folder/bin

cp activate.bat $out_folder/
cp activate.ps1 $out_folder/
cp install.bat $out_folder/
cp start_cmd.bat $out_folder/
cp start_ps.bat $out_folder/
cp $script_dir/../../bin/windows_amd64/vecu.exe $out_folder/bin/
cp $script_dir/../README.txt $out_folder/
echo "$version" > "$out_folder/version.txt"
cp ../../NOTICES $out_folder/
cp ../../LICENSE $out_folder/

curl --fail -L $devspace_url -o $out_folder/bin/vecu-devspace.exe

curl --fail -L $vscode_url -o $temp_folder/vscode.zip
mkdir -p $out_folder/vscode
(cd $out_folder/vscode && unzip -q $temp_folder/vscode.zip)
mkdir -p $out_folder/vscode/data
mkdir -p $out_folder/vscode/bootstrap/extensions
curl --fail -L -o - $remotessh_url | gunzip -c >$out_folder/vscode/bootstrap/extensions/$remotessh_filename
curl --fail -L -o - $remotesshedit_url | gunzip -c >$out_folder/vscode/bootstrap/extensions/$remotesshedit_filename
curl --fail -L -o - $remoteexplorer_url | gunzip -c >$out_folder/vscode/bootstrap/extensions/$remoteexplorer_filename

curl --fail -L $xpra_url -o $temp_folder/xpra.zip
# https://superuser.com/questions/518347/equivalent-to-tars-strip-components-1-in-unzip
unzip -q -d $temp_folder/xpra $temp_folder/xpra.zip
xpra_folder=$temp_folder/xpra/*
mv $xpra_folder $out_folder/xpra

rm -rf $temp_folder
zip -r $zip_file_versioned vecu-tools
