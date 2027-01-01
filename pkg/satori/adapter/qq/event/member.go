package event

import (
	"strings"

	"github.com/WindowsSov8forUs/botgo-plus/dto"
	"github.com/satori-protocol-go/satori-go/pkg/satori/adapter/qq/convert"
	"github.com/satori-protocol-go/satori-go/pkg/satori/internal/xhtml"
	"github.com/satori-protocol-go/satori-go/pkg/satori/model/channel"
	satorievent "github.com/satori-protocol-go/satori-go/pkg/satori/model/event"
	"github.com/satori-protocol-go/satori-go/pkg/satori/model/guild"
	"github.com/satori-protocol-go/satori-go/pkg/satori/model/guildmember"
	"github.com/satori-protocol-go/satori-go/pkg/satori/model/guildrole"
	"github.com/satori-protocol-go/satori-go/pkg/satori/model/login"
	"github.com/satori-protocol-go/satori-go/pkg/satori/model/message"
	"github.com/satori-protocol-go/satori-go/pkg/satori/model/user"
)

func (c *Converter) makeGuildMemberEvent(
	loginValue *login.Login,
	data map[string]any,
	eventType satorievent.EventType,
) *satorievent.Event {
	memberDTO := &dto.Member{}
	_ = decodeInto(data, memberDTO)

	memberValue := c.memberFromDTO(memberDTO)
	if memberValue == nil {
		memberValue = &guildmember.GuildMember{
			User: &user.User{Id: valueAsString(data["user_id"])},
			Nick: valueAsString(data["nick"]),
		}
	}
	guildID := firstNonEmpty(memberDTO.GuildID, valueAsString(data["guild_id"]))
	guildValue := &guild.Guild{Id: guildID}
	if guildID == "" {
		guildValue = nil
	}
	operatorID := firstNonEmpty(memberDTO.OpUserID, valueAsString(data["op_user_id"]))
	operatorValue := &user.User{Id: operatorID}
	if operatorID == "" {
		operatorValue = nil
	}
	var roleValue *guildrole.GuildRole
	if len(memberDTO.Roles) > 0 && memberDTO.Roles[0] != "" {
		roleValue = &guildrole.GuildRole{Id: memberDTO.Roles[0]}
	}
	return &satorievent.Event{
		Type:      eventType,
		Timestamp: pickEventTimestamp(data),
		Login:     loginValue,
		Guild:     guildValue,
		User:      memberValue.User,
		Member:    memberValue,
		Operator:  operatorValue,
		Role:      roleValue,
	}
}

func (c *Converter) makeGroupMemberEvent(loginValue *login.Login, data map[string]any, eventType satorievent.EventType) *satorievent.Event {
	groupID := firstNonEmpty(valueAsString(data["group_openid"]), valueAsString(data["group_id"]))
	memberID := valueAsString(data["member_openid"])
	member := &guildmember.GuildMember{User: &user.User{Id: memberID, Name: valueAsString(data["username"])}}
	if role := valueAsString(data["member_role"]); role != "" {
		member.Roles = []*guildrole.GuildRole{{Id: role}}
	}
	evt := &satorievent.Event{Type: eventType, Timestamp: pickEventTimestamp(data), Login: loginValue,
		Channel: &channel.Channel{Id: groupID, Type: channel.ChannelTypeText}, Guild: &guild.Guild{Id: groupID}, User: member.User, Member: member}
	if operator := valueAsString(data["op_member_openid"]); operator != "" {
		evt.Operator = &user.User{Id: operator}
	}
	if eventType == satorievent.EventTypeGuildMemberRequest {
		if data["auto_approved"] != nil {
			evt.Type = satorievent.EventTypeInternal
		} else {
			requestID := valueAsString(data["join_request_id"])
			evt.Message = &message.Message{
				Id:      convert.ComposeGroupJoinRequestID(groupID, memberID, requestID),
				Content: groupJoinContent(objectValue(data["verify_info"])),
			}
		}
		if timestamp, ok := parseTimestampAny(data["apply_at"]); ok {
			evt.Timestamp = timestamp
		}
	}
	return evt
}

func groupJoinContent(info map[string]any) string {
	if text, ok := info["verify_message"].(string); ok && text != "" {
		return xhtml.Escape(text, false)
	}
	questions, _ := info["review_qa_list"].([]any)
	var lines []string
	for _, item := range questions {
		qa := objectValue(item)
		question, _ := qa["question"].(string)
		answer, _ := qa["answer"].(string)
		if question != "" || answer != "" {
			lines = append(lines, "Q: "+question, "A: "+answer)
		}
	}
	return xhtml.Escape(strings.Join(lines, "\n"), false)
}
