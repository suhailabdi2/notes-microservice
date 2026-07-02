package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Note struct {
	ID        string
	Title     string
	Content   string
	UserID    string
	CreatedAt time.Time
	UpdatedAt *time.Time
}

func CreateNote(ctx context.Context, pool *pgxpool.Pool, note *Note) (*Note, error) {
	ReturningNote := Note{
		Title:   note.Title,
		Content: note.Content,
		UserID:  note.UserID,
	}
	row := pool.QueryRow(ctx, "insert into notes (title,content,user_id) values($1,$2,$3) returning id,created_at;", note.Title, note.Content, note.UserID)
	if err := row.Scan(&ReturningNote.ID, &ReturningNote.CreatedAt); err != nil {
		return nil, err
	}
	return &ReturningNote, nil

}
func DeleteNote(ctx context.Context, pool *pgxpool.Pool, noteID string) error {
	if _, err := pool.Exec(ctx, "delete from notes where id =$1;", noteID); err != nil {
		return err
	}
	return nil
}
func GetNote(ctx context.Context, pool *pgxpool.Pool, noteID string, user_ID string) (note *Note, err error) {
	var NoteResponse Note
	row := pool.QueryRow(ctx, "SELECT id, title, content, user_id, created_at, updated_at FROM notes WHERE id = $1 AND user_id=$2;", noteID, user_ID)
	if err := row.Scan(&NoteResponse.ID, &NoteResponse.Title, &NoteResponse.Content, &NoteResponse.UserID, &NoteResponse.CreatedAt, &NoteResponse.UpdatedAt); err != nil {
		return nil, err
	}
	return &NoteResponse, nil
}
func ListNotes(ctx context.Context, pool *pgxpool.Pool, userID string) ([]Note, error) {
	var notes []Note
	rows, err := pool.Query(ctx, "select id, title, content, user_id, created_at, updated_at from notes where user_id = $1;", userID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var note Note
		if err := rows.Scan(&note.ID, &note.Title, &note.Content, &note.UserID, &note.CreatedAt, &note.UpdatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, note)
	}
	return notes, nil
}
func UpdateNote(ctx context.Context, pool *pgxpool.Pool, note Note, userID string) (*Note, error) {
	var NoteResponse Note
	row := pool.QueryRow(ctx, "update notes set title =$1,  content=$2,updated_at=$3 where id=$4 and user_id=$5 returning id, title, content, user_id, created_at, updated_at", note.Title, note.Content, time.Now(), note.ID, note.UserID)
	if err := row.Scan(&NoteResponse.ID, &NoteResponse.Title, &NoteResponse.Content, &NoteResponse.UserID, &NoteResponse.CreatedAt, &NoteResponse.UpdatedAt); err != nil {
		return nil, err
	}
	return &NoteResponse, nil
}
