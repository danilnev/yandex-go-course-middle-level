package main

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"time"
)

type Ticket struct {
	Ticket string
	User   string
	Status string
	Date   time.Time
}

func StatusIsRight(status *string) bool {
	return *status == "Готово" || *status == "В работе" || *status == "Не будет сделано"
}

func GetTasks(ctx context.Context, r io.Reader, w io.Writer, user, status *string, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := ctx.Err(); err != nil {
		return err
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	stringData := string(data)

	lines := strings.Split(stringData, "\n")

	tickets := &[]Ticket{}

	if status != nil && !StatusIsRight(status) {
		return json.NewEncoder(w).Encode(tickets)
	}

	for _, line := range lines {
		splitted := strings.Split(line, "_")
		if len(splitted) != 4 {
			continue
		}
		line_ticket, line_user, line_status := splitted[0], splitted[1], splitted[2]
		if !StatusIsRight(&line_status) {
			continue
		}
		line_date, err := time.Parse("2006-01-02", splitted[3])
		if err == nil {
			if (user == nil || *user == line_user) && (status == nil || *status == line_status) {
				*tickets = append(*tickets, Ticket{
					Ticket: line_ticket,
					User:   line_user,
					Status: line_status,
					Date:   line_date,
				})
			}
		}
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return json.NewEncoder(w).Encode(tickets)
}
