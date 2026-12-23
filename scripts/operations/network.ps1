param([ValidateSet('Check','Apply','Remove','Audit')][string]$Action,
      [ValidateRange(1024,65535)][int]$Port,[ipaddress]$Gateway,[string]$Cidr,[string]$Exe)
$ErrorActionPreference='Stop'
$name="Watercooler-WSL-$Port"
$owner='Private Watercooler NAT v1'
$policy=New-Object -ComObject HNetCfg.FwPolicy2
$all=@(Get-NetFirewallRule -PolicyStore ActiveStore)
$managed=@($all | Where-Object {$_.Name -eq $name})
if($managed.Count -gt 1 -or ($managed.Count -and $managed[0].Description -ne $owner)){throw 'Foreign rule name'}
if($Action -eq 'Remove'){
    if($managed.Count){Remove-NetFirewallRule -Name $name}
    exit 0
}
if($Cidr -notmatch '^\d+\.\d+\.\d+\.\d+/\d+$'){throw 'Invalid subnet'}
$nic=@(Get-NetIPAddress -IPAddress $Gateway.IPAddressToString -AddressFamily IPv4 | Where-Object {$_.InterfaceAlias -like 'vEthernet (WSL*'})
if($nic.Count -ne 1){throw 'WSL adapter mismatch'}
foreach($profile in 1,2,4){
    if(!$policy.FirewallEnabled($profile) -or $policy.DefaultInboundAction($profile) -ne 0){throw 'Check default inbound policy'}
}
$possible=@($all | Where-Object {$_.Enabled -eq 'True' -and $_.Direction -eq 'Inbound' -and $_.Action -eq 'Allow' -and !$_.PackageFamilyName -and $_.Name -ne $name})
$apps=@{}
$possible | Get-NetFirewallApplicationFilter | ForEach-Object {$apps[$_.InstanceID]=$_.Program}
foreach($rule in $possible){
    $app=$apps[$rule.Name]
    if($app -and $app -ne 'Any' -and [Environment]::ExpandEnvironmentVariables($app) -ne $Exe){continue}
    $service=($rule | Get-NetFirewallServiceFilter).Service
    if($service -and $service -ne 'Any'){continue}
    $filter=$rule | Get-NetFirewallPortFilter
    if($filter.Protocol -notin 'TCP','Any',6,256){continue}
    foreach($range in $filter.LocalPort){
        if(!$range -or $range -eq 'Any' -or $range -eq '*' -or $range -eq "$Port" -or ($range -match '^(\d+)-(\d+)$' -and [int]$Matches[1] -le $Port -and [int]$Matches[2] -ge $Port)){
            throw "Review overlapping inbound rule: $($rule.Name)"
        }
    }
}
if($Action -eq 'Audit'){exit 0}
if($Action -eq 'Apply'){
    if($managed.Count){Remove-NetFirewallRule -Name $name}
    # Windows stores an interface as a GUID, and WSL gets a new adapter after a restart.
    # The gateway address limits the rule to that adapter without going stale.
    New-NetFirewallRule -Name $name -DisplayName $name -Description $owner -Direction Inbound -Action Allow -Protocol TCP -Program $Exe -LocalPort $Port -LocalAddress $Gateway.IPAddressToString -RemoteAddress $Cidr -Profile Any | Out-Null
}
$r=Get-NetFirewallRule -PolicyStore ActiveStore -Name $name -ErrorAction SilentlyContinue
if(!$r){exit 10}
$addr=$r | Get-NetFirewallAddressFilter
$ports=$r | Get-NetFirewallPortFilter
$iface=$r | Get-NetFirewallInterfaceFilter
$program=$r | Get-NetFirewallApplicationFilter
$prefix=[int]$Cidr.Split('/')[1]
$mask=(0..3 | ForEach-Object {[int](256-[Math]::Pow(2,8-[Math]::Min(8,[Math]::Max(0,$prefix-8*$_))))}) -join '.'
$alternate=$Cidr.Split('/')[0]+'/'+$mask
if($r.Description -ne $owner -or $r.Action -ne 'Allow' -or $r.Direction -ne 'Inbound' -or $r.Enabled -ne 'True' -or $r.Profile -ne 'Any' -or $ports.Protocol -ne 'TCP' -or ($ports.LocalPort -join ',') -ne "$Port" -or ($iface.InterfaceAlias -join ',') -ne 'Any' -or $program.Program -ne $Exe -or ($addr.LocalAddress -join ',') -ne $Gateway.IPAddressToString -or ($addr.RemoteAddress -join ',') -notin @($Cidr,$alternate)){exit 10}
exit 0
