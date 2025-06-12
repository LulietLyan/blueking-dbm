package types

type AddonOperation string

const (
	InstallAddonOP   AddonOperation = "installAddon"
	UninstallAddonOP AddonOperation = "uninstallAddon"
	UpgradeAddonOP   AddonOperation = "upgradeAddon"
)
