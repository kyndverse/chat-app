import { API_URL } from '$lib/config/api';

import type { Room, RoomListResponse } from '$lib/types/room';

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
