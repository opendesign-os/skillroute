package models

import (
	"time"

	"github.com/opendesign-os/skillroute/services/router/internal/domain"
)

type EvalQuery struct {
	After int64 `query:"after" doc:"分页游标：上一页最后一次评测的 id；按时间倒序"`
	Limit int32 `query:"limit" default:"20" minimum:"1" maximum:"100"`
}

type EvalPath struct {
	ID int64 `path:"id" doc:"评测 id"`
}

type Cell struct {
	Expected string `json:"expected" enum:"route,ambiguous,no_route" doc:"评测集标注的决策"`
	Actual   string `json:"actual" enum:"route,ambiguous,no_route" doc:"路由给出的决策"`
	Count    int    `json:"count"`
}

type Eval struct {
	ID          int64               `json:"id"`
	At          time.Time           `json:"at"`
	Dataset     string              `json:"dataset" doc:"评测集名称；门禁只和同一评测集上一次通过的评测比较"`
	Cases       int                 `json:"cases" doc:"任务数"`
	Config      string              `json:"config" doc:"路由配置版本"`
	Catalog     int64               `json:"catalog" doc:"技能库版本"`
	Model       string              `json:"model" doc:"重排模型；没有重排时为空"`
	Passed      bool                `json:"passed" doc:"是否通过上线门禁"`
	Baseline    *int64              `json:"baseline" nullable:"true" doc:"门禁比较的评测 id；没有可比较的评测时为 null"`
	Scores      domain.Scores       `json:"scores" doc:"各阶段指标：recall、full 是 Recall@50、FullRecall@50，hit、ndcg、coverage 是 Hit@1、nDCG@3、FullCoverage@3，ece 是校准误差，cost 是平均期望代价，negative 是反例误推荐率，success、ask 是任务成功率和反问率，adoption 是近 30 天线上采纳率，latency 是 P95 延迟（毫秒）"`
	Confusion   []Cell              `json:"confusion" doc:"决策的混淆矩阵"`
	Reliability []domain.Bin        `json:"reliability" doc:"可靠性曲线：把校准后的概率分成 10 段，每段的平均概率、实际命中率和样本数"`
	Checks      []domain.Check      `json:"checks" doc:"门禁逐项结论：recall 不能下降，hit 下降不超过 1 个百分点，negative 不能上升，latency 不超过 800 毫秒"`
	Calibration *domain.Calibration `json:"calibration,omitempty" doc:"用这次评测的重排分拟合的校准参数，可以写进配置的 calibration；没有重排分时不返回"`
}

type Evals struct {
	Evals []Eval `json:"evals"`
	Next  int64  `json:"next,omitempty" doc:"下一页的游标，作为 after 传入；为空表示没有下一页"`
}
