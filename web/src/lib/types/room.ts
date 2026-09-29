export type RoomType = 'default' | 'group';

export type RoomMemberRole = 'owner' | 'admin' | 'member';

export type Room = {
	id: number;
	name: string;
	slug: string;
	type: RoomType;
	created_by?: number | null;
	created_at: string;
	member_role?: RoomMemberRole;
};

export type RoomMember = {
	room_id: number;
	user_id: number;
	username: string;
	role: RoomMemberRole;
	joined_at: string;
};

export type RoomListResponse = {
	data: Room[];
};
