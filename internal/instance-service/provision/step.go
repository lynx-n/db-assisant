package provision

import "context"

// Step 是 Workflow 的最小执行单元。创建和运维流程都由声明式 Step 列表组成。
type Step struct {
	Code       StepCode
	Title      string
	Optional   bool
	When       func(*RunState) bool
	Run        func(ctx context.Context, state *RunState) error
	Compensate func(ctx context.Context, state *RunState) error
}

// Workflow 是某个云、某个数据库按自身能力组装出来的步骤列表。
type Workflow struct {
	Kind  WorkflowKind
	Steps []Step
}

func (w *Workflow) Append(steps ...Step) {
	w.Steps = append(w.Steps, steps...)
}

func (w *Workflow) InsertBefore(code StepCode, step Step) bool {
	for i := range w.Steps {
		if w.Steps[i].Code == code {
			w.Steps = append(w.Steps, Step{})
			copy(w.Steps[i+1:], w.Steps[i:])
			w.Steps[i] = step
			return true
		}
	}
	return false
}

func (w *Workflow) Replace(code StepCode, step Step) bool {
	for i := range w.Steps {
		if w.Steps[i].Code == code {
			w.Steps[i] = step
			return true
		}
	}
	return false
}

func (w *Workflow) Remove(code StepCode) bool {
	for i := range w.Steps {
		if w.Steps[i].Code == code {
			w.Steps = append(w.Steps[:i], w.Steps[i+1:]...)
			return true
		}
	}
	return false
}

func (w Workflow) Has(code StepCode) bool {
	for _, step := range w.Steps {
		if step.Code == code {
			return true
		}
	}
	return false
}

func (w Workflow) Codes() []StepCode {
	codes := make([]StepCode, 0, len(w.Steps))
	for _, step := range w.Steps {
		codes = append(codes, step.Code)
	}
	return codes
}
