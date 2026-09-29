import { createRoom, getRooms } from '$lib/services/room.service';

import type { Room } from '$lib/types/room';

class RoomStore {
	rooms = $state<Room[]>([]);

	selectedRoom = $state<Room | null>(null);

	loading = $state(false);

	creating = $state(false);

	error = $state('');

	async load() {
		this.loading = true;
		this.error = '';

		try {
			this.rooms = await getRooms();

			/*
			 * Default room seperti General
			 * selalu diprioritaskan.
			 */
			const defaultRoom = this.rooms.find((room) => room.type === 'default');

			this.selectedRoom = defaultRoom ?? this.rooms[0] ?? null;
		} catch (error) {
			console.error('failed to load rooms:', error);

			this.error = error instanceof Error ? error.message : 'Failed to load rooms';

			this.rooms = [];
			this.selectedRoom = null;
		} finally {
			this.loading = false;
		}
	}

	async create(name: string): Promise<Room> {
		this.creating = true;
		this.error = '';

		try {
			const room = await createRoom(name);

			/*
			 * Tidak perlu refetch seluruh list.
			 * Backend sudah mengembalikan room.
			 */
			this.rooms = [...this.rooms, room];

			return room;
		} catch (error) {
			const message = error instanceof Error ? error.message : 'Failed to create room';

			this.error = message;

			throw error;
		} finally {
			this.creating = false;
		}
	}

	remove(roomID: number) {
		this.rooms = this.rooms.filter((room) => room.id !== roomID);

		if (this.selectedRoom?.id === roomID) {
			const defaultRoom = this.rooms.find((room) => room.type === 'default');

			this.selectedRoom = defaultRoom ?? this.rooms[0] ?? null;
		}
	}

	select(room: Room) {
		this.selectedRoom = room;
	}

	clear() {
		this.rooms = [];
		this.selectedRoom = null;
		this.error = '';
	}
}

export const roomStore = new RoomStore();
