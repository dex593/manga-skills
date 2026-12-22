$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName UIAutomationClient, UIAutomationTypes
$element = [Windows.Automation.AutomationElement]
$scope = [Windows.Automation.TreeScope]
function condition($property, $value) {
    New-Object Windows.Automation.PropertyCondition $property, $value
}
$process = Get-Process -Id ([int]$env:GWB_LOGIN_PID)
$ownWindow = [Windows.Automation.AndCondition]::new(
    (condition $element::ProcessIdProperty $process.Id),
    (condition $element::ClassNameProperty 'Chrome_WidgetWin_1'))
$tab = condition $element::ClassNameProperty 'Tab'
$omnibox = condition $element::ClassNameProperty 'OmniboxViewViews'
$finish = $env:GWB_FINISH_LOGIN -eq 'true'
$origin = [uri]$env:GWB_LOGIN_ORIGIN
$sawWindow = $false
$emptySince = $null
$requestedClose = $false
$returnedSince = $null
while (!$process.HasExited) {
    try {
        $windows = $element::RootElement.FindAll($scope::Children, $ownWindow)
        if ($windows.Count) {
            $sawWindow = $true
            $emptySince = $null
        } elseif ($sawWindow -or $finish) {
            if (!$emptySince) { $emptySince = [DateTime]::UtcNow }
            if (([DateTime]::UtcNow - $emptySince).TotalSeconds -ge 2) {
                # Background Chrome can keep the profile locked after its last visible window closes.
                if (!$process.HasExited -and !$element::RootElement.FindAll($scope::Children, $ownWindow).Count) {
                    $exe = $process.Path
                    if ($exe -and !$process.HasExited) {
                        Start-Process -FilePath $exe -ArgumentList ('"--user-data-dir=' + $env:GWB_LOGIN_ROOT + '" chrome://quit/') -WindowStyle Hidden
                    }
                }
                exit 0
            }
        }
        if ($windows.Count -eq 1 -and !$requestedClose) {
            $window = $windows[0]
            if ($window.FindAll($scope::Descendants, $tab).Count -eq 1) {
                $returned = $false
                if (!$finish) {
                    $bar = $window.FindFirst($scope::Descendants, $omnibox)
                    if ($bar -and !$bar.Current.HasKeyboardFocus) {
                        $address = $bar.GetCurrentPattern([Windows.Automation.ValuePattern]::Pattern).Current.Value
                        if ($address -notmatch '^https?://') { $address = $origin.Scheme + '://' + $address }
                        $url = $null
                        $returned = [uri]::TryCreate($address, [UriKind]::Absolute, [ref]$url) -and
                            !$url.UserInfo -and $url.GetLeftPart([UriPartial]::Authority) -eq $origin.AbsoluteUri.TrimEnd('/') -and
                            $url.AbsolutePath -cmatch '^(?:/|/c/[A-Za-z0-9_-]+/?|/(?:u/[0-9]+/)?(?:app(?:/[A-Za-z0-9_-]+)?|prompts/[A-Za-z0-9_-]+)/?)$'
                    }
                }
                if (!$returned) { $returnedSince = $null }
                elseif (!$returnedSince) { $returnedSince = [DateTime]::UtcNow }
                # The address changes before Gemini finishes initializing the signed-in profile.
                if ($finish -or ($returnedSince -and ([DateTime]::UtcNow - $returnedSince).TotalSeconds -ge 2)) {
                    $window.GetCurrentPattern([Windows.Automation.WindowPattern]::Pattern).Close()
                    if ($finish) { exit 0 }
                    $requestedClose = $true
                }
            }
        } else { $returnedSince = $null }
    } catch [Windows.Automation.ElementNotAvailableException] { }
    if ($finish -and $windows.Count) { exit 1 }
    Start-Sleep -Milliseconds 800
}
