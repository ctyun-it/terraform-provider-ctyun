package business

const (
	PgsqlProdRunningStatusStarted             = 0
	pgsqlProdRunningStatusRestarting          = 1
	PgsqlProdRunningStatusBackup              = 2
	PgsqlProdRunningStatusRecovering          = 3
	PgsqlProdRunningStatusStopped             = 1001
	PgsqlProdRunningStatusRecoveryFailed      = 1006
	PgsqlProdRunningStatusVipUnavailable      = 1007
	PgsqlProdRunningStatusGatewayUnavailable  = 1008
	PgsqlProdRunningStatusMasterUnavailable   = 1009
	PgsqlProdRunningStatusSlaveUnavailable    = 1010
	PgsqlProdRunningStatusInstanceMaintenance = 1021
	PgsqlProdRunningStatusActivating          = 2000
	PgsqlProdRunningStatusUnsubscribed        = 2002
	PgsqlProdRunningStatusExpanding           = 2005
	PgsqlProdRunningStatusFreeze              = 2011

	PgsqlProdOrderStatusRunning    = 0
	PgsqlProdOrderStatusFreeze     = 1
	PgsqlProdOrderStatusDelete     = 2
	PgsqlProdOrderStatusProcessing = 3
	PgsqlProdOrderStatusFailure    = 4
	PgsqlProdOrderStatusExpanding  = 5

	PgsqlStorageTypeBackUp = "backup"
	PgsqlStorageTypeMaster = "master"

	PgsqlNodeTypeMaster = "master"

	PgsqlAccountTypeNormal   = "normal"
	PgsqlAccountTypeAdvanced = "advanced"

	PgsqlBackupTypeAuto     = 1
	PgsqlBackupTypeManual   = 2
	PgsqlBackupTypeRecovery = 3

	PgsqlBackupTypeAutoStr     = "auto"
	PgsqlBackupTypeManualStr   = "manual"
	PgsqlBackupTypeRecoveryStr = "recovery"

	PgsqlBackupResultING     = 0
	PgsqlBackupResultING1    = 2
	PgsqlBackupResultSuccess = 3
	PgsqlBackupResultFail    = 5

	PgsqlBackupResultINGStr     = "ing"
	PgsqlBackupResultSuccessStr = "success"
	PgsqlBackupResultFailStr    = "fail"

	PgsqlNodeTypeReadNode = "readNode"

	PgsqlProdSpecNameRead   = "只读实例"
	PgsqlProdSpecNameSingle = "单机版"
	PgsqlProdSpecNameMS     = "一主一备"
	PgsqlProdSpecNameM2S    = "一主两备"
)

var PgsqlBackupTypeMapConv = map[int32]string{
	PgsqlBackupTypeAuto:     PgsqlBackupTypeAutoStr,
	PgsqlBackupTypeManual:   PgsqlBackupTypeManualStr,
	PgsqlBackupTypeRecovery: PgsqlBackupTypeRecoveryStr,
}

var PgsqlBackupResultMapConv = map[int32]string{
	PgsqlBackupResultING:     PgsqlBackupResultINGStr,
	PgsqlBackupResultING1:    PgsqlBackupResultINGStr,
	PgsqlBackupResultFail:    PgsqlBackupResultFailStr,
	PgsqlBackupResultSuccess: PgsqlBackupResultSuccessStr,
}

var PgsqlProdOrderStatus = []int32{
	PgsqlProdOrderStatusRunning,
	PgsqlProdOrderStatusFreeze,
	PgsqlProdOrderStatusDelete,
	PgsqlProdOrderStatusProcessing,
	PgsqlProdOrderStatusFailure,
	PgsqlProdOrderStatusExpanding,
}

var PgsqlProdRunningStatus = []int32{
	PgsqlProdRunningStatusStarted,
	pgsqlProdRunningStatusRestarting,
	PgsqlProdRunningStatusBackup,
	PgsqlProdRunningStatusRecovering,
	PgsqlProdRunningStatusStopped,
	PgsqlProdRunningStatusRecoveryFailed,
	PgsqlProdRunningStatusVipUnavailable,
	PgsqlProdRunningStatusGatewayUnavailable,
	PgsqlProdRunningStatusMasterUnavailable,
	PgsqlProdRunningStatusSlaveUnavailable,
	PgsqlProdRunningStatusInstanceMaintenance,
	PgsqlProdRunningStatusActivating,
	PgsqlProdRunningStatusUnsubscribed,
	PgsqlProdRunningStatusExpanding,
	PgsqlProdRunningStatusFreeze,
}

var PgsqlNodeNumDict = map[string]int32{
	"Single1222":       1,
	"MasterSlave1222":  2,
	"Single1419":       1,
	"MasterSlave1419":  2,
	"Single1322":       1,
	"MasterSlave1322":  2,
	"ReadOnly1222":     -1,
	"ReadOnly1322":     -1,
	"ReadOnly1419":     -1,
	"Single1514":       1,
	"MasterSlave1514":  2,
	"ReadOnly1514":     -1,
	"Master2Slave1222": 3,
	"Master2Slave1419": 3,
	"Master2Slave1322": 3,
	"Master2Slave1514": 3,
	"Single1610":       1,
	"MasterSlave1610":  2,
	"Master2Slave1610": 3,
	"ReadOnly1610":     -1,
}

var PgsqlAccountTypes = []string{
	PgsqlAccountTypeAdvanced,
	PgsqlAccountTypeNormal,
}

var PgsqlProdSpecNodeNumDict = map[string]int32{
	PgsqlProdSpecNameRead:   1,
	PgsqlProdSpecNameSingle: 1,
	PgsqlProdSpecNameMS:     2,
	PgsqlProdSpecNameM2S:    3,
}
