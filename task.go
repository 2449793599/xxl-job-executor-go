package xxl

import (
	"context"
	"fmt"
	"runtime/debug"
)

// TaskFunc 任务执行函数
type TaskFunc func(cxt context.Context, param *RunReq) string

// Task 任务
type Task struct {
	Id        int64
	Name      string
	Ext       context.Context // 上下文
	Param     *RunReq
	fn        TaskFunc           // 业务函数
	Cancel    context.CancelFunc // 取消任务（Context）
	StartTime int64
	EndTime   int64
	// 日志
	log Logger
}

// Run 运行任务
func (t *Task) Run(callback func(code int64, msg string)) {

	defer func(cancel func()) { // 异常处理

		if err := recover(); err != nil {

			t.log.Info(t.Info()+" panic: %v", err)

			debug.PrintStack() // 堆栈跟踪

			callback(FailureCode, fmt.Sprintf("task panic:%v", err)) // 异常回调

			cancel() // 结束业务函数

		}

	}(t.Cancel)

	msg := t.fn(t.Ext, t.Param)

	callback(SuccessCode, msg) // 正常回调

	return

}

// Info 任务信息
func (t *Task) Info() string {
	return fmt.Sprintf("任务ID[%d]任务名称[%s]参数:%s", t.Id, t.Name, t.Param.ExecutorParams)
}
