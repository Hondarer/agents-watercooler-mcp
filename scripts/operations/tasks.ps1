# Manage the scheduled tasks Watercooler-Production (wc.py serve) and Watercooler-Daily (wc.py daily).
#   Install  register the tasks that are missing
#   Remove   delete the tasks
#   Check    print the state of the tasks; an error when one is missing
#   Plan     print what Install would register, without registering it
# A task of the same name with another description or command is an error for every action.
param([ValidateSet('Install','Remove','Check','Plan')]$Action,[string]$Python)
$ErrorActionPreference='Stop'
$owner='Watercooler private v1'
$user=[Security.Principal.WindowsIdentity]::GetCurrent().Name
$service=New-Object -ComObject Schedule.Service
$service.Connect()
$folder=$service.GetFolder('\')
foreach($kind in 'Production','Daily'){
    $name="Watercooler-$kind"
    $cmd=if($kind -eq 'Production'){'serve'}else{'daily'}
    $arg='-B "'+(Join-Path $PSScriptRoot 'wc.py')+'" '+$cmd
    # 1 = include hidden tasks.
    $old=$folder.GetTasks(1) | Where-Object {$_.Name -eq $name}
    if($old){
        if($old.Definition.RegistrationInfo.Description -ne $owner -or $old.Definition.Actions.Item(1).Path -ne $Python -or $old.Definition.Actions.Item(1).Arguments -ne $arg){throw "Task collision: $name"}
        if($Action -eq 'Remove'){$folder.DeleteTask($name,0)}
        else{Write-Output "$name $($old.State) last=$($old.LastTaskResult)"}
        continue
    }
    if($Action -eq 'Remove'){continue}
    if($Action -eq 'Check'){throw "Missing task: $name"}
    $t=$service.NewTask(0)
    $t.RegistrationInfo.Description=$owner
    $t.Principal.UserId=$user
    # Run in the session of the signed-in user (3 = interactive token), not elevated (0 = LUA).
    $t.Principal.LogonType=3
    $t.Principal.RunLevel=0
    # 0 = run a program.
    $a=$t.Actions.Create(0)
    $a.Path=$Python
    $a.Arguments=$arg
    $a.WorkingDirectory=$PSScriptRoot
    $s=$t.Settings
    # 2 = ignore a new start while the task runs. wc.py relies on it.
    $s.MultipleInstances=2
    $s.StartWhenAvailable=$true
    $s.DisallowStartIfOnBatteries=$false
    $s.StopIfGoingOnBatteries=$false
    $s.ExecutionTimeLimit='PT0S'
    $s.RestartInterval='PT1M'
    $s.RestartCount=5
    if($kind -eq 'Production'){
        # 9 = at logon.
        $trigger=$t.Triggers.Create(9)
        $trigger.UserId=$user
    }else{
        # 2 = daily, repeated every 5 minutes for the whole day.
        $trigger=$t.Triggers.Create(2)
        $trigger.StartBoundary=(Get-Date).Date.ToString('yyyy-MM-ddTHH:mm:ss')
        $trigger.DaysInterval=1
        $trigger.Repetition.Interval='PT5M'
        $trigger.Repetition.Duration='P1D'
    }
    # 2 = create, which fails when the task exists; 3 = interactive token.
    if($Action -eq 'Install'){$null=$folder.RegisterTaskDefinition($name,$t,2,$user,$null,3)}
    Write-Output "$Action $name"
}
