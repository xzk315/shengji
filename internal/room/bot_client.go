package room

import "upgrade-lan/internal/transport"

type botClient struct {
	uid    string
	roomID string
}

var _ transport.Client = (*botClient)(nil)

func (c *botClient) UID() string    { return c.uid }
func (c *botClient) RoomID() string { return c.roomID }
func (c *botClient) SendJSON(v any) error {
	return nil
}
func (c *botClient) Close() error { return nil }

