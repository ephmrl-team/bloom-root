package message

import (
	"context"
	"errors"

	"github.com/ephmrl-team/bloom-root/domain"
	"github.com/ephmrl-team/bloom-root/logger"
	"github.com/slipe-fun/skid-v4/pkg/identity"
)

type Direction string

const (
	DirectionBefore Direction = "before"
	DirectionAfter  Direction = "after"
)

func (m *MessageManager) GetMessages(
	ctx context.Context,
	chatID int,
	messageID int,
	direction Direction,
	encryptionKey []byte,
	syncKey []byte,
	userIdentity *identity.User,
	recipientIdentity *identity.User,
) ([]domain.Message, error) {
	var messages *[]domain.RawMessageWithReply
	var err error
	if direction == DirectionAfter {
		messages, err = m.messageClient.GetMessagesAfter(ctx, chatID, messageID)
		if err != nil {
			return nil, err
		}
	} else if direction == DirectionBefore {
		messages, err = m.messageClient.GetMessagesBefore(ctx, chatID, messageID)
		if err != nil {
			return nil, err
		}
	} else {
		return nil, errors.New("unknown direction")
	}

	if messages == nil {
		return []domain.Message{}, nil
	}

	var result []domain.Message
	for i := range *messages {
		message, err := m.decryptMessageWithReply(
			&(*messages)[i],
			encryptionKey,
			syncKey,
			userIdentity,
			recipientIdentity,
		)
		if err != nil {
			logger.Warn("message", "message decrypt failed", "chat_id", chatID, "message_id", (*messages)[i].ID, "error", err)
			continue
		}

		result = append(result, *message)
	}

	return result, nil
}

type ThreadPage struct {
	Messages  []domain.Message
	HasBefore bool
	HasAfter  bool
}

func (m *MessageManager) GetThreadMessages(
	ctx context.Context,
	chatID int,
	messageID int,
	beforeID int,
	afterID int,
	count int,
	encryptionKey []byte,
	syncKey []byte,
	userIdentity *identity.User,
	recipientIdentity *identity.User,
) (*ThreadPage, error) {
	thread, err := m.messageClient.GetThreadMessages(ctx, chatID, messageID, beforeID, afterID, count)
	if err != nil {
		return nil, err
	}

	if thread == nil {
		return &ThreadPage{Messages: []domain.Message{}}, nil
	}

	result := &ThreadPage{
		Messages:  make([]domain.Message, 0, len(thread.Replies)+1),
		HasBefore: thread.HasBefore,
		HasAfter:  thread.HasAfter,
	}

	if thread.Root != nil {
		root, err := m.decryptMessageWithReply(
			thread.Root,
			encryptionKey,
			syncKey,
			userIdentity,
			recipientIdentity,
		)
		if err != nil {
			logger.Warn("message", "thread root decrypt failed", "chat_id", chatID, "message_id", thread.Root.ID, "error", err)
		} else {
			result.Messages = append(result.Messages, *root)
		}
	}

	for i := range thread.Replies {
		reply, err := m.decryptMessageWithReply(
			thread.Replies[i],
			encryptionKey,
			syncKey,
			userIdentity,
			recipientIdentity,
		)
		if err != nil {
			logger.Warn("message", "thread reply decrypt failed", "chat_id", chatID, "message_id", thread.Replies[i].ID, "error", err)
			continue
		}

		result.Messages = append(result.Messages, *reply)
	}

	return result, nil
}

func (m *MessageManager) decryptMessageWithReply(
	msg *domain.RawMessageWithReply,
	encryptionKey []byte,
	syncKey []byte,
	userIdentity *identity.User,
	recipientIdentity *identity.User,
) (*domain.Message, error) {
	decryptedMessage, err := m.DecryptMessage(msg, encryptionKey, syncKey, userIdentity, recipientIdentity)
	if err != nil {
		return nil, err
	}
	if decryptedMessage == nil {
		return nil, errors.New("decrypted message is nil")
	}

	var replyToMessage *domain.MessageWithDecryptedData
	if msg.ReplyToMessage != nil {
		decryptedReply, err := m.DecryptMessage(&domain.RawMessageWithReply{
			RawMessage: *msg.ReplyToMessage,
		}, encryptionKey, syncKey, userIdentity, recipientIdentity)
		if err != nil || decryptedReply == nil {
			msg.ReplyTo = nil
			msg.ReplyToMessage = nil
		} else {
			replyToMessage = &domain.MessageWithDecryptedData{
				RawMessageWithReply: domain.RawMessageWithReply{
					RawMessage: *msg.ReplyToMessage,
				},
				Message: *decryptedReply,
			}
		}
	}

	return &domain.Message{
		MessageWithDecryptedData: domain.MessageWithDecryptedData{
			RawMessageWithReply: *msg,
			Message:             *decryptedMessage,
		},
		ReplyToMessage: replyToMessage,
	}, nil
}
