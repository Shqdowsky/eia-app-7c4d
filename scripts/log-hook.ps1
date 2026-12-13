# Hook script used by .claude/settings.json (see ai-logs/README.md).
#
# Modes:
#   SubagentStop - log the finished subagent's transcript
#   Stop         - log the new lines of the main session's transcript
#   BlockGit     - PreToolUse guard: refuse git/gh commands that change anything (exit code 2)
#
# Every transcript produces two files:
#   ai-logs/<name>.md           clean log: messages verbatim, tool calls as one-line stubs
#   ai-logs/raw/<name>.full.md  full log: complete tool inputs and results in fenced blocks
#
# Claude Code passes the hook input as JSON on stdin.
param(
	[Parameter(Mandatory = $true)]
	[ValidateSet('SubagentStop', 'Stop', 'BlockGit')]
	[string]$Mode
)

$ErrorActionPreference = 'Stop'

# Any failure below lands here: write it to ai-logs/.state/hook-errors.log (so it is
# easy to find) and exit 1. Exit code 1 is a non-blocking hook error: Claude Code keeps
# going and shows the stderr text in verbose mode (Ctrl+O). Never exit 2 here for the
# logging modes, because exit code 2 on a Stop hook would stop Claude from finishing.
trap {
	try {
		$errDir = Join-Path (Join-Path (Split-Path -Parent $PSScriptRoot) 'ai-logs') '.state'
		New-Item -ItemType Directory -Force -Path $errDir | Out-Null
		$stamp = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ss.fffZ')
		$line = "[$stamp] mode=$Mode agent=$env:AGENT_NAME error=$($_.Exception.Message) at line $($_.InvocationInfo.ScriptLineNumber)"
		Add-Content -Path (Join-Path $errDir 'hook-errors.log') -Value $line
	} catch { }
	[Console]::Error.WriteLine("log-hook.ps1 ($Mode) failed: $($_.Exception.Message)")
	exit 1
}

try { [Console]::InputEncoding = [System.Text.Encoding]::UTF8 } catch { }
$root = Split-Path -Parent $PSScriptRoot
$logDir = Join-Path $root 'ai-logs'
$rawDir = Join-Path $logDir 'raw'
$raw = [Console]::In.ReadToEnd()
if (-not $raw) { exit 0 }
$in = $raw | ConvertFrom-Json

# ---------- BlockGit ----------
if ($Mode -eq 'BlockGit') {
	$cmd = [string]$in.tool_input.command
	$gitPattern = '\bgit(\.exe)?\s+(-[-\w]+(\s+\S+)?\s+)*(add|commit|push|pull|fetch|checkout|switch|branch|merge|rebase|reset|restore|stash|tag|cherry-pick|revert|clean|rm|mv|init|remote|config|worktree)\b'
	$ghPattern = '(^|[;&|(\s])gh(\.exe)?\s'
	if ($cmd -match $gitPattern -or $cmd -match $ghPattern) {
		[Console]::Error.WriteLine('Blocked: agents must not run git or gh commands that change anything. The owner does all git work. Read-only git status/diff/log are allowed.')
		exit 2
	}
	exit 0
}

# ---------- Text helpers ----------

# Drop system-reminder and local-command noise that Claude Code injects into messages.
function Remove-Noise([string]$text) {
	$pattern = '(?s)<(system-reminder|local-command-caveat|command-name|command-message|command-args|local-command-stdout|local-command-stderr)>.*?</\1>'
	return ([regex]::Replace($text, $pattern, '')).Trim()
}

# Only redact values that look like real secrets, so documentation examples such as
# JWT_SECRET=change-me or postgres://user:password@localhost stay readable.
$script:placeholder = '(?i)example|change|your|secret|placeholder|xxx|\*|<|>|\$\{|\.\.\.|random'
function Hide-Secret([string]$text) {
	# JWT_SECRET=<32+ characters of base64/hex-like text>
	$text = [regex]::Replace($text, '(?i)(JWT_SECRET\s*[=:]\s*["'']?)([A-Za-z0-9+/=_\-]{32,})', {
		param($m)
		if ($m.Groups[2].Value -match $script:placeholder) { return $m.Value }
		return $m.Groups[1].Value + '[REDACTED]'
	})
	# postgres://user:<16+ character password>@host
	$text = [regex]::Replace($text, '(?i)(postgres(?:ql)?://[^:/\s@]+:)([^@\s]{16,})(@)', {
		param($m)
		if ($m.Groups[2].Value -match $script:placeholder) { return $m.Value }
		return $m.Groups[1].Value + '[REDACTED]' + $m.Groups[3].Value
	})
	return $text
}

# PowerShell 5.1 ConvertTo-Json writes <, > and ' as <, >, '. Turn them back.
function ConvertFrom-UnicodeEscape([string]$text) {
	return [regex]::Replace($text, '\\u([0-9a-fA-F]{4})', {
		param($m)
		return [string][char][Convert]::ToInt32($m.Groups[1].Value, 16)
	})
}

# Wrap text in a code fence that is longer than any backtick run inside the text.
function Format-Fenced([string]$text) {
	$longest = 0
	foreach ($m in [regex]::Matches($text, '`+')) {
		if ($m.Length -gt $longest) { $longest = $m.Length }
	}
	$fence = '`' * [Math]::Max(3, $longest + 1)
	return "$fence`n$text`n$fence"
}

# ---------- Tool helpers ----------

function Format-ToolInput($toolInput) {
	if ($null -eq $toolInput) { return '(no input)' }
	$lines = foreach ($prop in $toolInput.PSObject.Properties) {
		$value = $prop.Value
		if ($value -is [string]) {
			if ($value.Contains("`n")) { "$($prop.Name):`n$value" } else { "$($prop.Name): $value" }
		} else {
			"$($prop.Name): " + (ConvertFrom-UnicodeEscape (ConvertTo-Json -InputObject $value -Depth 10))
		}
	}
	return ($lines -join "`n")
}

# The one argument that says what a tool call did, shown in the clean log.
function Get-KeyArgument($toolInput) {
	if ($null -eq $toolInput) { return '' }
	$keys = 'command', 'file_path', 'pattern', 'query', 'url', 'description', 'skill', 'prompt', 'path'
	$value = $null
	foreach ($key in $keys) {
		$candidate = $toolInput.$key
		if ($candidate -is [string] -and $candidate) { $value = $candidate; break }
	}
	if (-not $value) {
		foreach ($prop in $toolInput.PSObject.Properties) {
			if ($prop.Value -is [string] -and $prop.Value) { $value = $prop.Value; break }
		}
	}
	if (-not $value) { return '' }
	$value = ($value -replace '\s+', ' ').Trim()
	if ($value.Length -gt 120) { $value = $value.Substring(0, 117) + '...' }
	return $value
}

function Get-ResultText($content) {
	if ($content -is [string]) { return $content }
	$texts = foreach ($part in $content) {
		if ($part.type -eq 'image') { '[image omitted]' } elseif ($part.text) { $part.text }
	}
	return ($texts -join "`n")
}

# ---------- Locate transcript and output files ----------

if ($Mode -eq 'SubagentStop') {
	$transcript = $in.agent_transcript_path
	$name = if ($in.agent_type) { [string]$in.agent_type } else { 'subagent' }
} else {
	$transcript = $in.transcript_path
	# A session started as an agent (for example `claude --agent backend-developer`) is a
	# main session, so the Stop hook handles it. The owner names it with AGENT_NAME.
	$name = if ($env:AGENT_NAME) { $env:AGENT_NAME } else { '00-orchestrator' }
}
if (-not $transcript -or -not (Test-Path $transcript)) { exit 0 }
$name = $name -replace '[^\w.-]', '_'
$cleanFile = Join-Path $logDir "$name.md"
$fullFile = Join-Path $rawDir "$name.full.md"

New-Item -ItemType Directory -Force -Path $rawDir | Out-Null

# The Stop hook fires after every turn, so remember how many transcript lines
# were already written and only append the new ones.
$stateDir = Join-Path $logDir '.state'
New-Item -ItemType Directory -Force -Path $stateDir | Out-Null
$transcriptName = Split-Path -Leaf $transcript
$stateFile = Join-Path $stateDir ($transcriptName + '.count')
$done = 0
if (Test-Path $stateFile) { $done = [int](Get-Content $stateFile -Raw) }

$lines = @(Get-Content -Path $transcript -Encoding UTF8)
if ($lines.Count -le $done) { exit 0 }

# ---------- Convert new transcript lines ----------

$clean = New-Object System.Collections.Generic.List[string]
$full = New-Object System.Collections.Generic.List[string]
$processed = $done

for ($i = $done; $i -lt $lines.Count; $i++) {
	$line = $lines[$i]
	if (-not $line.Trim()) { $processed = $i + 1; continue }
	try {
		$entry = $line | ConvertFrom-Json
	} catch {
		# A half-written last line: leave it for the next run.
		if ($i -eq $lines.Count - 1) { break }
		$processed = $i + 1
		continue
	}
	$processed = $i + 1
	if ($entry.type -ne 'user' -and $entry.type -ne 'assistant') { continue }
	if ($entry.isMeta -eq $true) { continue }

	$content = $entry.message.content
	if ($content -is [string]) {
		$blocks = @([pscustomobject]@{ type = 'text'; text = $content })
	} else {
		$blocks = @($content)
	}

	$cleanParts = New-Object System.Collections.Generic.List[string]
	$fullParts = New-Object System.Collections.Generic.List[string]
	$onlyResults = $true

	foreach ($block in $blocks) {
		switch ($block.type) {
			'text' {
				$onlyResults = $false
				$text = Remove-Noise ([string]$block.text)
				if ($text) { $cleanParts.Add($text); $fullParts.Add($text) }
			}
			'tool_use' {
				$onlyResults = $false
				$arg = Get-KeyArgument $block.input
				$cleanParts.Add($(if ($arg) { "[$($block.name): $arg]" } else { "[$($block.name)]" }))
				$fullParts.Add("**tool_use: $($block.name)**`n`n" + (Format-Fenced (Format-ToolInput $block.input)))
			}
			'tool_result' {
				$isError = ($block.is_error -eq $true)
				$cleanParts.Add($(if ($isError) { '[Result: error]' } else { '[Result: ok]' }))
				$resultText = Remove-Noise (Get-ResultText $block.content)
				if (-not $resultText) { $resultText = '(empty)' }
				$label = if ($isError) { '**tool_result (error)**' } else { '**tool_result**' }
				$fullParts.Add("$label`n`n" + (Format-Fenced $resultText))
			}
		}
	}

	if ($cleanParts.Count -eq 0) { continue }
	$role = if ($onlyResults) { 'tool' } else { [string]$entry.type }
	$ts = $entry.timestamp
	if ($ts -is [datetime]) { $ts = $ts.ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ss.fffZ') }
	if (-not $ts) { $ts = (Get-Date).ToUniversalTime().ToString('yyyy-MM-ddTHH:mm:ss.fffZ') }

	$clean.Add("### [$ts] $role`n`n$(Hide-Secret ($cleanParts -join "`n`n"))`n")
	$full.Add("### [$ts] $role`n`n$(Hide-Secret ($fullParts -join "`n`n"))`n")
}

# ---------- Write ----------

$utf8 = New-Object System.Text.UTF8Encoding($false)
function Add-Log([string]$path, [string]$title, [string]$body, [bool]$newTranscript) {
	$text = ''
	if (-not (Test-Path $path)) { $text += "# $title`n`n" }
	if ($newTranscript) { $text += "## Transcript $transcriptName`n`n" }
	$text += $body
	[System.IO.File]::AppendAllText($path, $text, $utf8)
}

if ($clean.Count -gt 0) {
	$isNew = ($done -eq 0)
	Add-Log $cleanFile "$name log" (($clean -join "`n") + "`n") $isNew
	Add-Log $fullFile "$name full log" (($full -join "`n") + "`n") $isNew
}
Set-Content -Path $stateFile -Value $processed
exit 0
