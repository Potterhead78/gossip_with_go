package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"naveena/gossip_with_go/internal/model"
	"naveena/gossip_with_go/internal/repository"
)

const maxNameLength = 50
const maxDescriptionLength = 500
const maxTitleLength = 250
const maxBodyLength = 500
const maxCommentLength = 500

type Forum struct {
	Store *repository.Store
}

func validate(text string, max int) error {
	text = strings.TrimSpace(text)
	if !(utf8.ValidString(text)) || (text == "") || (utf8.RuneCountInString(text) > max) {
		return fmt.Errorf("Text must contain 1-%d characters!", max)
	}
	return nil
}

func (f *Forum) Topics(ctx context.Context, limit, offset int) ([]model.Topic, error) {
	return f.Store.Topics(ctx, limit, offset)
}

func (f *Forum) Topic(ctx context.Context, id int) (model.Topic, error) {
	return f.Store.GetTopic(ctx, id)
}

func (f *Forum) Posts(ctx context.Context, viewer, topicID, limit, offset int) ([]model.Post, error) {
	return f.Store.Posts(ctx, viewer, topicID, limit, offset)
}

func (f *Forum) Post(ctx context.Context, id, viewer int) (model.Post, error) {
	return f.Store.GetPost(ctx, id, viewer)
}

func (f *Forum) Comments(ctx context.Context, postID, viewer int) ([]model.Comment, error) {
	return f.Store.Comments(ctx, postID, viewer)
}

func (f *Forum) CreateTopic(ctx context.Context, userID int, name string, description string) (model.Topic, error) {
	err := validate(name, maxNameLength)
	if err != nil {
		return model.Topic{}, err
	}

	err = validate(description, maxDescriptionLength)
	if err != nil {
		return model.Topic{}, err
	}

	id, err := f.Store.CreateTopic(ctx, userID, name, description)
	if err != nil {
		return model.Topic{}, err
	}

	return f.Store.GetTopic(ctx, id)
}

func (f *Forum) UpdateTopic(ctx context.Context, userID, id int, name *string, description *string) (model.Topic, error) {
	if name == nil && description == nil {
		return model.Topic{}, errors.New("You need to give a name or description to update.")
	}

	topic, err := f.Store.GetTopic(ctx, id)
	if err != nil {
		return model.Topic{}, err
	}

	if topic.ModeratorID != userID {
		return model.Topic{}, errors.New("You must be a moderator to edit this topic.")
	}
	if topic.DeletedAt != nil {
		return model.Topic{}, errors.New("This topic is read-only.")
	}

	err = validate(*name, maxNameLength)
	if err != nil {
		return model.Topic{}, err
	}

	err = validate(*description, maxDescriptionLength)
	if err != nil {
		return model.Topic{}, err
	}

	err = f.Store.UpdateTopic(ctx, id, *name, *description)
	if err != nil {
		return model.Topic{}, err
	}

	return f.Store.GetTopic(ctx, id)
}

func (f *Forum) DeleteTopic(ctx context.Context, userID, id int) error {
	topic, err := f.Store.GetTopic(ctx, id)

	if err != nil {
		return err
	}
	if topic.ModeratorID != userID {
		return errors.New("You must be a moderator to delete this topic.")
	}
	if topic.DeletedAt != nil {
		return nil
	}

	return f.Store.DeleteTopic(ctx, id)
}

func (f *Forum) CreatePost(ctx context.Context, userID, topicID int, title string, body string) (model.Post, error) {
	err := validate(title, maxTitleLength)
	if err != nil {
		return model.Post{}, err
	}

	err = validate(body, maxBodyLength)
	if err != nil {
		return model.Post{}, err
	}

	var id int
	topic, err := f.Store.GetTopic(ctx, topicID)

	if err != nil {
		return model.Post{}, err
	}
	if topic.DeletedAt != nil {
		return model.Post{}, errors.New("This topic is read-only.")
	}

	id, err = f.Store.CreatePost(ctx, topicID, userID, title, body)
	if err != nil {
		return model.Post{}, err
	}

	return f.Store.GetPost(ctx, id, userID)
}

func (f *Forum) UpdatePost(ctx context.Context, userID, id int, title *string, body *string) (model.Post, error) {
	if title == nil && body == nil {
		return model.Post{}, errors.New("You need to give a title or body to update.")
	}

	post, err := f.Store.GetPost(ctx, id, userID)
	if err != nil {
		return model.Post{}, err
	}

	if (post.AuthorID == nil) || (*post.AuthorID != userID) {
		return model.Post{}, errors.New("You must be an author to edit this post.")
	}

	err = validate(*title, maxTitleLength)
	if err != nil {
		return model.Post{}, err
	}

	err = validate(*body, maxBodyLength)
	if err != nil {
		return model.Post{}, err
	}

	err = f.Store.UpdatePost(ctx, id, *title, *body)
	if err != nil {
		return model.Post{}, err
	}

	return f.Store.GetPost(ctx, id, userID)
}

func (f *Forum) DeletePost(ctx context.Context, userID, id int) error {
	post, err := f.Store.GetPost(ctx, id, userID)
	if err != nil {
		return err
	}

	if post.DeletedAt != nil {
		return errors.New("This post has already been deleted.")
	}

	if (post.AuthorID == nil || *post.AuthorID != userID) && post.ModeratorID != userID {
		return errors.New("You are not authorized to delete this post.")
	}

	return f.Store.DeletePost(ctx, id)
}

func (f *Forum) CreateComment(ctx context.Context, userID, postID int, comment string, parentID *int) (model.Comment, error) {
	err := validate(comment, maxCommentLength)
	if err != nil {
		return model.Comment{}, err
	}

	parent, err := f.Store.GetComment(ctx, *parentID, userID)

	if err != nil {
		return model.Comment{}, err
	}

	if parent.PostID != postID {
		return model.Comment{}, errors.New("Parent comment must belong to this post.")
	}

	if parent.DeletedAt != nil {
		return model.Comment{}, errors.New("You cannot reply directly to a deleted comment.")
	}

	id, err := f.Store.CreateComment(ctx, postID, userID, parentID, comment)
	if err != nil {
		return model.Comment{}, err
	}

	return f.Store.GetComment(ctx, id, userID)
}

func (f *Forum) UpdateComment(ctx context.Context, userID, id int, body string) (model.Comment, error) {
	err := validate(body, maxBodyLength)
	if err != nil {
		return model.Comment{}, err
	}

	comment, err := f.Store.GetComment(ctx, id, userID)
	if (comment.AuthorID == nil) || (*comment.AuthorID != userID) {
		return model.Comment{}, errors.New("You must be an author to edit this comment.")
	}

	err = f.Store.UpdateComment(ctx, id, body)
	if err != nil {
		return model.Comment{}, err
	}

	return f.Store.GetComment(ctx, id, userID)
}

func (f *Forum) DeleteComment(ctx context.Context, userID, id int) error {
	comment, err := f.Store.GetComment(ctx, id, userID)
	if err != nil {
		return err
	}

	if (comment.AuthorID == nil) || (*comment.AuthorID != userID) {
		return errors.New("You must be an author to delete this comment.")
	}

	return f.Store.DeleteComment(ctx, id)
}

func (f *Forum) VotePost(ctx context.Context, userID, id, value int, remove bool) error {
	if !remove && (value != 1) && (value != -1) {
		return errors.New("Vote must be 1 or -1.")
	}

	if remove {
		return f.Store.RemovePostVote(ctx, id, userID)
	}
	return f.Store.SetPostVote(ctx, id, userID, value)
}

func (f *Forum) VoteComment(ctx context.Context, userID, id, value int, remove bool) error {
	if !remove && (value != 1) && (value != -1) {
		return errors.New("Vote must be 1 or -1.")
	}

	if remove {
		return f.Store.RemoveCommentVote(ctx, id, userID)
	}
	return f.Store.SetCommentVote(ctx, id, userID, value)
}
