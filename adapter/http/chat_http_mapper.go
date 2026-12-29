package http

import (
	"github.com/EdwinRincon/browersfc-api/api/dto"
	"github.com/EdwinRincon/browersfc-api/domain"
)

// ChatChangeToDTO leaves out the author of each message.
func ChatChangeToDTO(change domain.ChatChange) dto.ChatChangeResponse {
	response := dto.ChatChangeResponse{
		Reset: change.Reset, Mode: string(change.Mode),
		Messages: make([]dto.ChatMessageResponse, len(change.Messages)),
		Deleted:  append([]uint64{}, change.Deleted...),
	}
	for i, message := range change.Messages {
		response.Messages[i] = dto.ChatMessageResponse{
			ID: message.ID, Nickname: message.Nickname, Text: message.Text, SentAt: message.SentAt,
		}
	}
	return response
}
