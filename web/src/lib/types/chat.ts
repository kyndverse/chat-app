export type ChatEventType =
	'message' | 'user_joined' | 'user_left' | 'users' | 'typing_start' | 'typing_stop';

export type ChatMessage = {
	type: ChatEventType;

	id?: number;

	username?: string;
	content?: string;

	users?: string[];

	created_at?: string;
};

export type StoredMessage = {
	id: number;
	username: string;
	content: string;
	created_at: string;
};
