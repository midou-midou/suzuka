package api

// SocketSendTestHook observes outgoing frames in transport tests.
var SocketSendTestHook func(*Socket, string, any)
