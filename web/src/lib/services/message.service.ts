import { API_URL } from '$lib/config/api';

import type { ChatMessage, StoredMessage } from '$lib/types/chat';

export async function getMessageHistory(room: string, limit = 50): Promise<ChatMessage[]> {
	const response = await fetch(
		`${API_URL}/api/rooms/${encodeURIComponent(room)}/messages?limit=${limit}`,
		{
			credentials: 'include'
		}
	);

	if (!response.ok) {
		throw new Error(`Failed to load history: ${response.status}`);
	}

	const messages: StoredMessage[] = await response.json();

	return messages.map((message) => ({
		type: 'message',
		id: message.id,
		username: message.username,
		content: message.content,
		created_at: message.created_at
	}));
}
