package notify

import (
	"fmt"
	"strings"
)

// appUserModelID matches the identity in cmd/ftm-desktop/winres/winres.json, so a toast
// is attributed to ftm instead of to the PowerShell host process.
const appUserModelID = "com.justcallmebryan.ftm"

// toastScript shows a Windows notice. Installed from the Store, ftm has an
// identity of its own and asking for a notifier just works. Otherwise Windows
// drops every notice from an app it hasn't been told about, without an error,
// so ftm registers its name first.
func toastScript(title, body string) string {
	return fmt.Sprintf(`$ErrorActionPreference = 'Stop'
[Windows.UI.Notifications.ToastNotificationManager, Windows.UI.Notifications, ContentType = WindowsRuntime] | Out-Null
[Windows.Data.Xml.Dom.XmlDocument, Windows.Data.Xml.Dom.XmlDocument, ContentType = WindowsRuntime] | Out-Null
$xml = New-Object Windows.Data.Xml.Dom.XmlDocument
$xml.LoadXml('<toast><visual><binding template="ToastGeneric"><text>%[1]s</text><text>%[2]s</text></binding></visual></toast>')
$toast = [Windows.UI.Notifications.ToastNotification]::new($xml)
try {
  $notifier = [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier()
} catch {
  $key = 'HKCU:\Software\Classes\AppUserModelId\%[3]s'
  if (-not (Test-Path $key)) { New-Item -Path $key -Force | Out-Null }
  Set-ItemProperty -Path $key -Name DisplayName -Value 'Foundry Tunnel Manager'
  $notifier = [Windows.UI.Notifications.ToastNotificationManager]::CreateToastNotifier('%[3]s')
}
$notifier.Show($toast)
`, escapeToast(title), escapeToast(body), appUserModelID)
}

// escapeToast makes text safe inside the XML and the single-quoted PowerShell
// string around it. PowerShell also ends a string at a curly quote, so all but
// plain characters go in as numbers.
func escapeToast(s string) string {
	var b strings.Builder
	for _, r := range s {
		switch {
		case r < ' ' || r == 0xFFFE || r == 0xFFFF:
			b.WriteByte(' ')
		case r > '~' || strings.ContainsRune(`&<>"'`, r):
			fmt.Fprintf(&b, "&#%d;", r)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// soundScript plays one of the sounds Windows has for every app. It waits for
// the sound, which stops when PowerShell ends.
func soundScript(t SoundType) string {
	name := "Asterisk"
	switch t {
	case SoundError:
		name = "Hand"
	case SoundWarning, SoundAlert:
		name = "Exclamation"
	}
	return fmt.Sprintf(`Add-Type -AssemblyName System; [System.Media.SystemSounds]::%s.Play(); Start-Sleep -Seconds 1`, name)
}
