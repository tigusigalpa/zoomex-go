package zoomex

type Category string

const (
	CategoryLinear  Category = "linear"
	CategoryInverse Category = "inverse"
	CategorySpot    Category = "spot"
	CategoryOption  Category = "option"
)

type OrderSide string

const (
	OrderSideBuy  OrderSide = "Buy"
	OrderSideSell OrderSide = "Sell"
)

type OrderType string

const (
	OrderTypeLimit  OrderType = "Limit"
	OrderTypeMarket OrderType = "Market"
)

type TimeInForce string

const (
	TimeInForceGTC      TimeInForce = "GTC"
	TimeInForceIOC      TimeInForce = "IOC"
	TimeInForceFOK      TimeInForce = "FOK"
	TimeInForcePostOnly TimeInForce = "PostOnly"
)

type OrderStatus string

const (
	OrderStatusNew             OrderStatus = "New"
	OrderStatusPartiallyFilled OrderStatus = "PartiallyFilled"
	OrderStatusFilled          OrderStatus = "Filled"
	OrderStatusCancelled       OrderStatus = "Cancelled"
	OrderStatusRejected        OrderStatus = "Rejected"
	OrderStatusCreated         OrderStatus = "Created"
	OrderStatusUntriggered     OrderStatus = "Untriggered"
	OrderStatusTriggered       OrderStatus = "Triggered"
	OrderStatusDeactivated     OrderStatus = "Deactivated"
	OrderStatusActive          OrderStatus = "Active"
)

type PositionMode string

const (
	PositionModeMergedSingle PositionMode = "MergedSingle"
	PositionModeBothSide     PositionMode = "BothSide"
)

type MarginMode string

const (
	MarginModeIsolated MarginMode = "ISOLATED_MARGIN"
	MarginModeCross    MarginMode = "REGULAR_MARGIN"
)

type TpSlMode string

const (
	TpSlModeFull    TpSlMode = "Full"
	TpSlModePartial TpSlMode = "Partial"
)

type AccountType string

const (
	AccountTypeContract AccountType = "CONTRACT"
	AccountTypeSpot     AccountType = "SPOT"
	AccountTypeFund     AccountType = "FUND"
	AccountTypeUnified  AccountType = "UNIFIED"
)

type TransferStatus string

const (
	TransferStatusSuccess TransferStatus = "SUCCESS"
	TransferStatusPending TransferStatus = "PENDING"
	TransferStatusFailed  TransferStatus = "FAILED"
)

type DepositStatus string

const (
	DepositStatusUnknown       DepositStatus = "0"
	DepositStatusToBeConfirmed DepositStatus = "1"
	DepositStatusProcessing    DepositStatus = "2"
	DepositStatusSuccess       DepositStatus = "3"
	DepositStatusFailed        DepositStatus = "4"
)

type WithdrawStatus string

const (
	WithdrawStatusSecurityCheck       WithdrawStatus = "SecurityCheck"
	WithdrawStatusPending             WithdrawStatus = "Pending"
	WithdrawStatusSuccess             WithdrawStatus = "success"
	WithdrawStatusCancelled           WithdrawStatus = "CancelByUser"
	WithdrawStatusRejected            WithdrawStatus = "Reject"
	WithdrawStatusExpired             WithdrawStatus = "Expire"
	WithdrawStatusBlockchainConfirmed WithdrawStatus = "BlockchainConfirmed"
)

type Interval string

const (
	Interval1m  Interval = "1"
	Interval3m  Interval = "3"
	Interval5m  Interval = "5"
	Interval15m Interval = "15"
	Interval30m Interval = "30"
	Interval1h  Interval = "60"
	Interval2h  Interval = "120"
	Interval4h  Interval = "240"
	Interval6h  Interval = "360"
	Interval12h Interval = "720"
	Interval1d  Interval = "D"
	Interval1w  Interval = "W"
	Interval1M  Interval = "M"
)
