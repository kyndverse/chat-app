import { API_URL } from '$lib/config/api';

import type { Room, RoomListResponse } from '$lib/types/room';

type CreateRoomResponse = {
	data: Room;
};

export async function getRooms(): Promise<Room[]> {
	const response = await fetch(`${API_URL}/api/rooms`, {
		credentials: 'include'
	});

	if (!response.ok) {
		throw new Error(`Failed to load rooms: ${response.status}`);
	}

	const result: RoomListResponse = await response.json();

	return result.data;
}

export async function createRoom(name: string): Promise<Room> {
	const response = await fetch(`${API_URL}/api/rooms`, {
		method: 'POST',

		headers: {
			'Content-Type': 'application/json'
		},

		credentials: 'include',

		body: JSON.stringify({
			name
		})
	});

	const result = await response.json();

	if (!response.ok) {
		throw new Error(result.error ?? 'Failed to create room');
	}

	const data = result as CreateRoomResponse;

	return data.data;
}
