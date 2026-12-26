package registrar

import (
	"github.com/alichz2001/gombrella/internal/eventbus"
	"github.com/alichz2001/gombrella/services/profile/service"
	"github.com/google/wire"
)

var ProviderSet_RegistrarProfileEvents = wire.NewSet(RegisterProfileEventHandlers)

// ProfileEvents marks that the profile subscriptions are on the events hub.
type ProfileEvents struct{}

// RegisterProfileEventHandlers registers the profile module's subscriptions
// under its consumer group, "profile".
func RegisterProfileEventHandlers(hub *eventbus.Hub, profile *service.ProfileService) (ProfileEvents, error) {
	return ProfileEvents{}, hub.Register("profile", profile.Subscriptions()...)
}
