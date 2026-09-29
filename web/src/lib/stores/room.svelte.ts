import { getRooms } from '$lib/services/room.service';

import type { Room } from '$lib/types/room';

class RoomStore {
	rooms = $state<Room[]>([]);

	selectedRoom = $state<Room | null>(null);

	loading = $state(false);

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
