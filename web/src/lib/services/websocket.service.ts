import { WS_URL } from '$lib/config/api';

export type SocketEvent = {
	type: string;
	content?: string;
};

export function createChatSocket(roomId: number): WebSocket {
	return new WebSocket(`${WS_URL}/ws?room_id=${roomId}`);
}

export function sendSocketEvent(socket: WebSocket, event: SocketEvent) {
	if (socket.readyState !== WebSocket.OPEN) {
		return false;
	}

	socket.send(JSON.stringify(event));

	return true;
}
