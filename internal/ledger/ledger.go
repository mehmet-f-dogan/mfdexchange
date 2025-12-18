package ledger

import "slices"

func IsValidAsset(asset string) bool {
	return slices.Contains(SupportedAssets, asset)
}
