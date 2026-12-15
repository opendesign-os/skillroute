package protocol

type Health struct {
	Database string `json:"database" doc:"数据库状态"`
	Catalog  int64  `json:"catalog" doc:"技能库版本：本地索引已应用的最大事件 id"`
	Skills   int    `json:"skills" doc:"本地索引里的技能数"`
}
