export type RoomType = 'default' | 'group';

export type Room = {
	id: number;
	name: string;
	slug: string;
	type: RoomType;
	created_by?: number | null;
	created_at: string;
};

export type RoomListResponse = {
	data: Room[];
};
