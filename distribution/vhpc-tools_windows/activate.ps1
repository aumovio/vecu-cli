$env:PATH = "$PSScriptRoot\bin;$PSScriptRoot\vscode;$PSScriptRoot\xpra;$env:PATH"
$env:KUBECONFIG = "$env:USERPROFILE\.vecu\cache\kubeconfig.yaml"

vecu completion powershell | Out-String | Invoke-Expression

function global:prompt {
    return "(vecu-tools) $PWD> "
}

$vecuCheck = & vecu list 2>$null
if ($LASTEXITCODE -eq 0) {
    # uses exisiting project configuration.
    Write-Output "You are already logged in to your vECU project."
} else {
    # login flow for VM usecase.
    # Obtain the project ID from EC2 metadata.
    Write-Output "Obtaining project ID."
    try {
        $token = Invoke-RestMethod -Method Put -Uri "http://169.254.169.254/latest/api/token" `
            -Headers @{ "X-aws-ec2-metadata-token-ttl-seconds" = "21600" }
    } catch {
        $token = $null
    }
    try {
        $projectId = Invoke-RestMethod -Uri "http://169.254.169.254/latest/meta-data/tags/instance/PROJECT_ID" `
            -Headers @{ "X-aws-ec2-metadata-token" = $token }
    } catch {
        $projectId = $null
    }
    try {
        $projectHost = Invoke-RestMethod -Uri "http://169.254.169.254/latest/meta-data/tags/instance/PROJECT_HOST" `
            -Headers @{ "X-aws-ec2-metadata-token" = $token }
    } catch {
        $projectHost = $null
    }
    if (-not $projectId -or -not $projectHost) {
        # login flow for non-VM usecase.
        $input = Read-Host "Please input your vECU Creator project url (e.g. https://prod.sca-caedge.aws.automotive.cloud/demo/ui/vm-list)."
        # Parse the URL
        if ($input -match 'https://([^\.]+)\.([^/]+)/([^/]+)/') {
            $stage = $matches[1]
            $projectHost = $matches[2]
            $projectId = $matches[3]
            $projectUrl = "https://$stage.$projectHost/$projectId/api"
        } else {
            Write-Host "Could not parse the URL. Please check the format."
            exit 1
        }
    } else {
        # Construct the project URL based on the project ID and host from VM metadata
        Write-Output "Logging in to project $projectId"
        $projectUrl = "https://$projectHost/$projectId/api"
    }

    # Ask the user to login
    Write-Host "`nPlease press enter and login with your vECU Creator username and password."
    Read-Host
    vecu config set-project $projectUrl

    # If vecu config set-project failed, display the project URL
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Setting the project URL '$projectUrl' failed"
    }
}

Write-Host "=============================="
Write-Host "Vecu Tools Environment activated"
Write-Host "=============================="
Write-Host "Tools are ready! Use these commands:"
Write-Host "- Visual Studio Code with Remote SSH plugin: ``code``"
Write-Host "- X Persistent Remote Applications: ``xpra``"
Write-Host "- DevSpace: ``vecu-devspace``"
Write-Host "- vecu-cli: ``vecu``"
