package handlers

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/suhailabdi2/notes-microservice/internal/repository"
	"github.com/suhailabdi2/notes-microservice/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type NotesServer struct {
	proto.UnimplementedNotesServiceServer
	Db *pgxpool.Pool
}

func (s *NotesServer) CreateNote(ctx context.Context, req *proto.CreateNoteRequest) (*proto.CreateNoteResponse, error) {
	userID := ctx.Value(UserIDKey).(string)
	RequestingNote := repository.Note{
		Title:   req.Title,
		Content: req.Content,
		UserID:  userID,
	}
	NewNote, err := repository.CreateNote(ctx, s.Db, &RequestingNote)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to create note")
	}
	ResponseNote := proto.Note{
		Id:        NewNote.ID,
		Title:     NewNote.Title,
		Content:   NewNote.Content,
		CreatedAt: timestamppb.New(NewNote.CreatedAt),
	}
	return &proto.CreateNoteResponse{
		Note: &ResponseNote,
	}, nil
}
func (s *NotesServer) GetNote(ctx context.Context, req *proto.GetNoteRequest) (*proto.GetNoteResponse, error) {
	userID := ctx.Value(UserIDKey).(string)
	newNote, err := repository.GetNote(ctx, s.Db, req.Id, userID)
	if err != nil {
		return nil, status.Error(codes.NotFound, "note not found")
	}
	return &proto.GetNoteResponse{
		Note: &proto.Note{
			Id:        newNote.ID,
			Title:     newNote.Title,
			Content:   newNote.Content,
			CreatedAt: timestamppb.New(newNote.CreatedAt),
		},
	}, nil
}
func (s *NotesServer) ListNotes(ctx context.Context, req *proto.ListNotesRequest) (*proto.ListNotesResponse, error) {
	userID := ctx.Value(UserIDKey).(string)
	var ResponseNotes []*proto.Note
	notes, err := repository.ListNotes(ctx, s.Db, userID)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list notes")
	}
	for _, value := range notes {
		note := proto.Note{
			Id:        value.ID,
			Title:     value.Title,
			Content:   value.Content,
			CreatedAt: timestamppb.New(value.CreatedAt),
		}
		ResponseNotes = append(ResponseNotes, &note)
	}
	return &proto.ListNotesResponse{
		Notes: ResponseNotes,
	}, nil
}
func (s *NotesServer) UpdateNote(ctx context.Context, req *proto.UpdateNoteRequest) (*proto.UpdateNoteResponse, error) {
	userID := ctx.Value(UserIDKey).(string)
	note, err := repository.UpdateNote(ctx, s.Db, repository.Note{ID: req.Id, Title: req.Title, Content: req.Content, UserID: userID}, userID)
	if err != nil {
		return nil, status.Error(codes.NotFound, "note not found or unauthorized to update")
	}

	return &proto.UpdateNoteResponse{
		Note: &proto.Note{
			Id:        note.ID,
			Title:     note.Title,
			Content:   note.Content,
			CreatedAt: timestamppb.New(note.CreatedAt),
		},
	}, nil
}
func (s *NotesServer) DeleteNote(ctx context.Context, req *proto.DeleteNoteRequest) (*proto.DeleteNoteResponse, error) {

	if err := repository.DeleteNote(ctx, s.Db, req.Id); err != nil {
		return nil, status.Error(codes.NotFound, "note not found")
	}
	return &proto.DeleteNoteResponse{
		Success: true,
	}, nil
}
