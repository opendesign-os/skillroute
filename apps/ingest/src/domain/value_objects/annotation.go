package value_objects

const (
	Author = "author"
	Rule   = "rule"
	Model  = "model"
)

var Fields = []string{"domain", "tags", "requires", "questions"}

type Requirement struct {
	Ref  string `json:"ref" doc:"技能名或 URI"`
	URI  string `json:"uri,omitempty" doc:"解析出的唯一技能 URI；解析不出时为空，留给人工确认"`
	From string `json:"from" enum:"author,rule,model" doc:"来源：作者声明、规则推断或模型生成"`
}

type Annotation struct {
	Domain    string        `json:"domain"`
	Tags      []string      `json:"tags"`
	Requires  []Requirement `json:"requires"`
	Questions []string      `json:"questions"`
	Model     string        `json:"model" doc:"生成用的模型；没有调用模型时为空"`
}

type Effective struct {
	Domain    string   `json:"domain"`
	Tags      []string `json:"tags"`
	Requires  []string `json:"requires"`
	Questions []string `json:"questions"`
}
