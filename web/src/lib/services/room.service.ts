import { API_URL } from '$lib/config/api';

import type { Room, RoomListResponse, RoomMember } from '$lib/types/room';

type CreateRoomResponse = {
	data: Room;
};

type RoomMembersResponse = {
	data: RoomMember[];
};

type AddMemberResponse = {
	data: RoomMember;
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

export async function getRoomMembers(roomID: number): Promise<RoomMember[]> {
	const response = await fetch(`${API_URL}/api/rooms/${roomID}/members`, {
		credentials: 'include'
	});

	const result = await response.json();

	if (!response.ok) {
		throw new Error(result.error ?? 'Failed to load members');
	}

	return (result as RoomMembersResponse).data;
}

export async function addRoomMember(roomID: number, username: string): Promise<RoomMember> {
	const response = await fetch(`${API_URL}/api/rooms/${roomID}/members`, {
		method: 'POST',

		headers: {
			'Content-Type': 'application/json'
		},

		credentials: 'include',

		body: JSON.stringify({
			username
		})
	});

	const result = await response.json();

	if (!response.ok) {
		throw new Error(result.error ?? 'Failed to add member');
	}

	return (result as AddMemberResponse).data;
}

export async function removeRoomMember(roomID: number, userID: number): Promise<void> {
	const response = await fetch(`${API_URL}/api/rooms/${roomID}/members/${userID}`, {
		method: 'DELETE',
		credentials: 'include'
	});

	if (!response.ok) {
		const result = await response.json();

		throw new Error(result.error ?? 'Failed to remove member');
	}
}

export async function leaveRoom(roomID: number): Promise<void> {
	const response = await fetch(`${API_URL}/api/rooms/${roomID}/leave`, {
		method: 'POST',
		credentials: 'include'
	});

	const result = await response.json();

	if (!response.ok) {
		throw new Error(result.error ?? 'Failed to leave room');
	}
}
