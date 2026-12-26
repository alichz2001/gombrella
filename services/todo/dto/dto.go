package dto

import (
	"github.com/alichz2001/gombrella/services/todo/api"
	"github.com/alichz2001/gombrella/services/todo/model"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// convertTodoStatus resolves the shared enum name through the generated proto
// lookup table. Unknown names (including the empty Go zero value) map to the
// proto's zero-valued unspecified sentinel.
func ConvertTodoStatus(in model.TodoStatus) api.TodoStatus {
	return api.TodoStatus(api.TodoStatus_value[in.String()])
}

// FromTodo converts a domain todo into its shared proto representation.
func FromTodo(t *model.Todo) *api.Todo {
	return &api.Todo{
		Id:        t.ID.String(),
		Title:     t.Title,
		Content:   t.Content,
		Completed: t.Completed,
		CreatedAt: timestamppb.New(t.CreatedAt),
		UpdatedAt: timestamppb.New(t.UpdatedAt),
		Status:    ConvertTodoStatus(t.Status),
	}
}
