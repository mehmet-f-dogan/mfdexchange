package ledger

const (
	AssetSAT = "SAT"
	AssetWEI = "WEI"
	AssetMFD = "MFD"
)

const (
	AccountTypeUser          = "user"
	AccountTypeHotWallet     = "hot_wallet"
	AccountTypeFeeCollection = "fee_collection"
	AccountTypeColdStorage   = "cold_storage"
	AccountTypeBlockchain    = "blockchain"
)

const (
	TxnTypeDeposit          = "deposit"
	TxnTypeWithdrawal       = "withdrawal"
	TxnTypeInternalTransfer = "internal_transfer"
	TxnTypeSwap             = "swap"
	TxnTypeFeeCollection    = "fee_collection"
	TxnTypeRefund           = "refund"
)

var SupportedAssets = []string{AssetSAT, AssetWEI, AssetMFD}
