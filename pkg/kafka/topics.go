package kafka

import "strings"

const (
	TopicUserRegistered      = "linker.user.registered"
	TopicUserUpdated         = "linker.user.updated"
	TopicBraceletLinked      = "linker.bracelet.linked"
	TopicBraceletUnlinked    = "linker.bracelet.unlinked"
	TopicNFCScanned          = "linker.nfc.scanned"
	TopicConnectionRequested = "linker.connection.requested"
	TopicConnectionAccepted  = "linker.connection.accepted"
	TopicConnectionRejected  = "linker.connection.rejected"
	TopicConnectionCreated   = "linker.connection.created"
	TopicEventCreated        = "linker.event.created"
	TopicParticipantJoined   = "linker.participant.joined"
)

func DLQTopic(topic string) string {
	return "linker.dlq." + strings.TrimPrefix(topic, "linker.")
}
