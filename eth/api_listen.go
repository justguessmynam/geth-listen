package eth

// StartListen opens a new listen session and starts recording transaction
// observations into <datadir>/listen-<name>.log. It returns the file path.
func (api *AdminAPI) StartListen(name string) (string, error) {
	return api.eth.listenSession.start(name, api.eth.handler.peerSnapshot())
}

// StopListen writes the session end record and stops recording.
func (api *AdminAPI) StopListen() error {
	return api.eth.listenSession.stop(api.eth.handler.peerSnapshot())
}

// ListenAPI exposes read-only queries about the listener's own peer set. It is
// kept apart from the admin namespace so that it can be opened to the sender
// node without exposing any write operation.
type ListenAPI struct {
	eth *Ethereum
}

// IsPeer reports whether the node with the given ID is currently connected.
// The ID is the same hex string shown as "id" by admin.peers.
func (api *ListenAPI) IsPeer(id string) bool {
	return api.eth.handler.peers.peer(id) != nil
}
