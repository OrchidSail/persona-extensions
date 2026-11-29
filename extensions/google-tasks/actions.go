package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type createArgs struct {
	Title      string `json:"title"`
	Notes      string `json:"notes,omitempty"`
	Due        string `json:"due,omitempty"`
	TaskListID string `json:"tasklist_id,omitempty"`
	Parent     string `json:"parent,omitempty"`
}

func (in *createArgs) validate(defaultList string) (map[string]any, string, error) {
	if err := validText(in.Title, 1024, false); err != nil || strings.TrimSpace(in.Title) == "" {
		return nil, "", errors.New("title must be nonempty and at most 1024 characters")
	}
	if err := validText(in.Notes, 8192, true); err != nil {
		return nil, "", err
	}
	listID := strings.TrimSpace(in.TaskListID)
	if listID == "" {
		listID = defaultList
	}
	if err := validID(listID); err != nil {
		return nil, "", err
	}
	if in.Parent != "" {
		if err := validID(in.Parent); err != nil {
			return nil, "", err
		}
	}
	body := map[string]any{"title": strings.TrimSpace(in.Title)}
	if in.Notes != "" {
		body["notes"] = in.Notes
	}
	if strings.TrimSpace(in.Due) != "" {
		rfc, err := toRFC3339Due(in.Due)
		if err != nil {
			return nil, "", err
		}
		body["due"] = rfc
	}
	return body, listID, nil
}

type updateArgs struct {
	TaskID              string  `json:"task_id"`
	TaskListID          string  `json:"tasklist_id,omitempty"`
	Title               *string `json:"title,omitempty"`
	Notes               *string `json:"notes,omitempty"`
	Due                 *string `json:"due,omitempty"`
	Status              *string `json:"status,omitempty"`
	Parent              *string `json:"parent,omitempty"`
	Previous            *string `json:"previous,omitempty"`
	DestinationTaskList *string `json:"destination_tasklist,omitempty"`
}

func (in *updateArgs) validate(defaultList string) (patch map[string]any, listID string, hasMove bool, err error) {
	if err = validID(in.TaskID); err != nil {
		return nil, "", false, err
	}
	listID = strings.TrimSpace(in.TaskListID)
	if listID == "" {
		listID = defaultList
	}
	if err = validID(listID); err != nil {
		return nil, "", false, err
	}
	patch = map[string]any{}
	if in.Title != nil {
		if err = validText(*in.Title, 1024, false); err != nil || strings.TrimSpace(*in.Title) == "" {
			return nil, "", false, errors.New("title must be nonempty and at most 1024 characters")
		}
		patch["title"] = strings.TrimSpace(*in.Title)
	}
	if in.Notes != nil {
		if err = validText(*in.Notes, 8192, true); err != nil {
			return nil, "", false, err
		}
		patch["notes"] = *in.Notes
	}
	if in.Due != nil {
		if strings.TrimSpace(*in.Due) == "" {
			patch["due"] = nil
		} else {
			rfc, dueErr := toRFC3339Due(*in.Due)
			if dueErr != nil {
				return nil, "", false, dueErr
			}
			patch["due"] = rfc
		}
	}
	if in.Status != nil {
		if *in.Status != "needsAction" && *in.Status != "completed" {
			return nil, "", false, errors.New("status must be needsAction or completed")
		}
		patch["status"] = *in.Status
		if *in.Status == "needsAction" {
			patch["completed"] = nil
		}
	}
	if in.Parent != nil && *in.Parent != "" {
		if err = validID(*in.Parent); err != nil {
			return nil, "", false, err
		}
		hasMove = true
	}
	if in.Previous != nil && *in.Previous != "" {
		if err = validID(*in.Previous); err != nil {
			return nil, "", false, err
		}
		hasMove = true
	}
	if in.DestinationTaskList != nil && *in.DestinationTaskList != "" {
		if err = validID(*in.DestinationTaskList); err != nil {
			return nil, "", false, err
		}
		hasMove = true
	}
	if len(patch) == 0 && !hasMove {
		return nil, "", false, errors.New("supply at least one field to update or move")
	}
	return patch, listID, hasMove, nil
}

type completeArgs struct {
	TaskID     string `json:"task_id"`
	TaskListID string `json:"tasklist_id,omitempty"`
	Completed  *bool  `json:"completed,omitempty"`
}

type deleteArgs struct {
	TaskID     string `json:"task_id"`
	TaskListID string `json:"tasklist_id,omitempty"`
}

func (a *app) describe(name string, raw json.RawMessage) (map[string]any, error) {
	defList := a.defaultListID()
	switch name {
	case "gtasks_delete":
		var in deleteArgs
		if err := decode(raw, &in); err != nil {
			return nil, err
		}
		if err := validID(in.TaskID); err != nil {
			return nil, err
		}
		listID := strings.TrimSpace(in.TaskListID)
		if listID == "" {
			listID = defList
		}
		if err := validID(listID); err != nil {
			return nil, err
		}
		return map[string]any{
			"title": "永久删除 Google Task",
			"body":  fmt.Sprintf("将从清单 %s 永久删除任务 %s", listID, in.TaskID),
		}, nil
	default:
		return nil, fmt.Errorf("unknown action %q", name)
	}
}

func (a *app) callDirectWrite(ctx context.Context, name string, raw json.RawMessage) (string, error) {
	defList := a.defaultListID()
	var text string
	var err error

	switch name {
	case "gtasks_create":
		var in createArgs
		if err = decode(raw, &in); err != nil {
			return "", err
		}
		body, listID, verr := in.validate(defList)
		if verr != nil {
			return "", verr
		}
		item, cerr := a.client.createTask(ctx, listID, body, in.Parent, "")
		if cerr != nil {
			a.record(cerr)
			return "", cerr
		}
		if item.ID == "" {
			return "", errors.New("Google Tasks returned no task ID")
		}
		a.noteLocallyCreatedTask(item)
		text = fmt.Sprintf("Created Google Task %s: %s", item.ID, item.Title)
	case "gtasks_update":
		var in updateArgs
		if err = decode(raw, &in); err != nil {
			return "", err
		}
		patch, listID, hasMove, verr := in.validate(defList)
		if verr != nil {
			return "", verr
		}
		parent, prev, dest := "", "", ""
		if in.Parent != nil {
			parent = *in.Parent
		}
		if in.Previous != nil {
			prev = *in.Previous
		}
		if in.DestinationTaskList != nil {
			dest = *in.DestinationTaskList
		}
		var item task
		if len(patch) > 0 {
			item, err = a.client.patchTask(ctx, listID, in.TaskID, patch)
			if err != nil {
				a.record(err)
				return "", err
			}
		}
		if hasMove {
			item, err = a.client.moveTask(ctx, listID, in.TaskID, parent, prev, dest)
			if err != nil {
				a.record(err)
				return "", err
			}
		}
		text = fmt.Sprintf("Updated Google Task %s: %s", item.ID, item.Title)
	case "gtasks_complete":
		var in completeArgs
		if err = decode(raw, &in); err != nil {
			return "", err
		}
		if err = validID(in.TaskID); err != nil {
			return "", err
		}
		listID := strings.TrimSpace(in.TaskListID)
		if listID == "" {
			listID = defList
		}
		if err = validID(listID); err != nil {
			return "", err
		}
		done := true
		if in.Completed != nil {
			done = *in.Completed
		}
		patch := map[string]any{"status": "completed"}
		if !done {
			patch = map[string]any{"status": "needsAction", "completed": nil}
		}
		item, perr := a.client.patchTask(ctx, listID, in.TaskID, patch)
		if perr != nil {
			a.record(perr)
			return "", perr
		}
		if done {
			text = fmt.Sprintf("Completed Google Task %s: %s", item.ID, item.Title)
		} else {
			text = fmt.Sprintf("Reopened Google Task %s: %s", item.ID, item.Title)
		}
	case "gtasks_delete":
		return "", errors.New("gtasks_delete is irreversible and requires confirmation via actions.do")
	default:
		return "", fmt.Errorf("unknown tool %q", name)
	}

	a.record(nil)
	if a.hub != nil {
		_ = a.hub.Invalidate(pageUI)
	}
	return text, nil
}

func (a *app) doAction(ctx context.Context, requestID, name string, raw json.RawMessage) (map[string]any, error) {
	defList := a.defaultListID()
	var key string
	var fn func() (string, error)

	switch name {
	case "gtasks_delete":
		var in deleteArgs
		if err := decode(raw, &in); err != nil {
			return nil, err
		}
		if err := validID(in.TaskID); err != nil {
			return nil, err
		}
		listID := strings.TrimSpace(in.TaskListID)
		if listID == "" {
			listID = defList
		}
		if err := validID(listID); err != nil {
			return nil, err
		}
		keyBytes, _ := json.Marshal(map[string]any{"action": name, "list": listID, "id": in.TaskID})
		key = string(keyBytes)
		fn = func() (string, error) {
			if err := a.client.deleteTask(ctx, listID, in.TaskID); err != nil {
				return "", err
			}
			return fmt.Sprintf("Deleted Google Task %s from list %s", in.TaskID, listID), nil
		}
	default:
		return nil, fmt.Errorf("unknown action %q", name)
	}

	text, err := a.receipts.commit(requestID, key, fn)
	if err != nil {
		return nil, err
	}
	a.record(nil)
	if a.hub != nil {
		_ = a.hub.Invalidate(pageUI)
	}
	return map[string]any{"text": text}, nil
}
