package zoomex

// Category identifies a Zoomex market category.
type Category string

// Category values identify the supported Zoomex market categories.
const (
	CategoryLinear  Category = "linear"
	CategoryInverse Category = "inverse"
	CategorySpot    Category = "spot"
	CategoryOption  Category = "option"
)

// OrderSide identifies the direction of an order or execution.
type OrderSide string

// OrderSide values identify supported trade directions.
const (
	OrderSideBuy  OrderSide = "Buy"
	OrderSideSell OrderSide = "Sell"
)

// OrderType identifies how an order is executed.
type OrderType string

// OrderType values identify supported order execution types.
const (
	OrderTypeLimit  OrderType = "Limit"
	OrderTypeMarket OrderType = "Market"
)

// TimeInForce identifies how long an order remains active.
type TimeInForce string

// TimeInForce values identify supported order lifetime policies.
const (
	TimeInForceGTC      TimeInForce = "GTC"
	TimeInForceIOC      TimeInForce = "IOC"
	TimeInForceFOK      TimeInForce = "FOK"
	TimeInForcePostOnly TimeInForce = "PostOnly"
)

// OrderStatus identifies the current state of an order.
type OrderStatus string

// OrderStatus values identify the order states reported by Zoomex.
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

// PositionMode identifies the account position mode.
type PositionMode string

// PositionMode values identify supported position modes.
const (
	PositionModeMergedSingle PositionMode = "MergedSingle"
	PositionModeBothSide     PositionMode = "BothSide"
)

// MarginMode identifies the account margin mode.
type MarginMode string

// MarginMode values identify supported margin modes.
const (
	MarginModeIsolated MarginMode = "ISOLATED_MARGIN"
	MarginModeCross    MarginMode = "REGULAR_MARGIN"
)

// TpSlMode identifies how take-profit and stop-loss orders are applied.
type TpSlMode string

// TpSlMode values identify supported take-profit and stop-loss modes.
const (
	TpSlModeFull    TpSlMode = "Full"
	TpSlModePartial TpSlMode = "Partial"
)

// AccountType identifies a Zoomex account.
type AccountType string

// AccountType values identify supported account types.
const (
	AccountTypeContract AccountType = "CONTRACT"
	AccountTypeSpot     AccountType = "SPOT"
	AccountTypeFund     AccountType = "FUND"
	AccountTypeUnified  AccountType = "UNIFIED"
)

// TransferStatus identifies the state of an internal transfer.
type TransferStatus string

// TransferStatus values identify internal transfer states.
const (
	TransferStatusSuccess TransferStatus = "SUCCESS"
	TransferStatusPending TransferStatus = "PENDING"
	TransferStatusFailed  TransferStatus = "FAILED"
)

// DepositStatus identifies the state of a deposit.
type DepositStatus string

// DepositStatus values identify deposit processing states.
const (
	DepositStatusUnknown       DepositStatus = "0"
	DepositStatusToBeConfirmed DepositStatus = "1"
	DepositStatusProcessing    DepositStatus = "2"
	DepositStatusSuccess       DepositStatus = "3"
	DepositStatusFailed        DepositStatus = "4"
)

// WithdrawStatus identifies the state of a withdrawal.
type WithdrawStatus string

// WithdrawStatus values identify withdrawal processing states.
const (
	WithdrawStatusSecurityCheck       WithdrawStatus = "SecurityCheck"
	WithdrawStatusPending             WithdrawStatus = "Pending"
	WithdrawStatusSuccess             WithdrawStatus = "success"
	WithdrawStatusCancelled           WithdrawStatus = "CancelByUser"
	WithdrawStatusRejected            WithdrawStatus = "Reject"
	WithdrawStatusExpired             WithdrawStatus = "Expire"
	WithdrawStatusBlockchainConfirmed WithdrawStatus = "BlockchainConfirmed"
)

// Interval identifies a candlestick time interval.
type Interval string

// Interval values identify supported candlestick time intervals.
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
