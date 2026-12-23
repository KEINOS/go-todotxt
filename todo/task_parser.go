package todo

import (
	"strings"
)

// taskParser handles parsing of a todo.txt task string into a Task struct.
type taskParser struct {
	text string
	task *Task
}

// newTaskParser creates a new taskParser instance.
func newTaskParser(text string) *taskParser {
	oriText := strings.Trim(text, whitespaces)
	task := new(Task)

	task.Original = oriText
	task.Todo = oriText
	task.clock = realClock{}

	return &taskParser{
		text: oriText,
		task: task,
	}
}

// parse performs the full parsing of the task.
func (p *taskParser) parse() (*Task, error) {
	err := p.parseCompleted()
	if err != nil {
		return nil, err
	}

	parsePriority(p.text, p.task)

	err = p.parseCreatedDate()
	if err != nil {
		return nil, err
	}

	p.parseContexts()
	p.parseProjects()

	err = p.parseAdditionalTags()
	if err != nil {
		return nil, err
	}

	p.finalizeTodo()

	return p.task, nil
}

// parseCompleted checks and parses the completed status.
func (p *taskParser) parseCompleted() error {
	if completedRx.MatchString(p.text) {
		err := parseCompleted(p.text, p.task)
		if err != nil {
			return wrapErr(err, "failed to parse completed status")
		}
	}

	return nil
}

// parseCreatedDate checks and parses the created date.
func (p *taskParser) parseCreatedDate() error {
	return wrapErr(parseCreatedDate(p.text, p.task), "failed to parse created date")
}

// parseContexts checks and parses contexts.
func (p *taskParser) parseContexts() {
	if !strings.Contains(p.text, contextPrefix) {
		return
	}

	p.task.Contexts = getSlice(p.text, contextRx)
	if len(p.task.Contexts) > 0 {
		p.task.Todo = contextRx.ReplaceAllString(p.task.Todo, emptyStr)
	}
}

// parseProjects checks and parses projects.
func (p *taskParser) parseProjects() {
	if !strings.Contains(p.text, projectPrefix) {
		return
	}

	p.task.Projects = getSlice(p.text, projectRx)
	if len(p.task.Projects) > 0 {
		p.task.Todo = projectRx.ReplaceAllString(p.task.Todo, emptyStr)
	}
}

// parseAdditionalTags checks and parses additional tags.
func (p *taskParser) parseAdditionalTags() error {
	if !strings.Contains(p.text, ":") {
		return nil
	}

	return wrapErr(parseAdditionalTags(p.text, p.task), "failed to parse additional tags")
}

// finalizeTodo trims whitespaces from the Todo text.
func (p *taskParser) finalizeTodo() {
	p.task.Todo = strings.Trim(p.task.Todo, "\t\n\r\f ")
}
