import { createChatSocket, sendSocketEvent } from '$lib/services/websocket.service';

import { getMessageHistory } from '$lib/services/message.service';

import type { ChatMessage } from '$lib/types/chat';

class ChatStore {
	room = $state('general');

	connected = $state(false);
	connecting = $state(false);

	connectionError = $state('');

	messages = $state<ChatMessage[]>([]);

	onlineUsers = $state<string[]>([]);
	typingUsers = $state<string[]>([]);

	private socket: WebSocket | null = null;

	private currentUsername = '';

	private typing = false;

	private typingTimeout: ReturnType<typeof setTimeout> | null = null;

	private historyLoaded = false;

	private pendingEvents: ChatMessage[] = [];

	connect(roomName: string, currentUsername: string) {
		const cleanRoom = roomName.trim();

		if (!cleanRoom) {
			this.connectionError = 'Room is required.';

			return;
		}

		this.disconnect();

		this.room = cleanRoom;
		this.currentUsername = currentUsername;

		this.connecting = true;
		this.connected = false;

		this.connectionError = '';

		this.messages = [];
		this.onlineUsers = [];
		this.typingUsers = [];

		this.pendingEvents = [];
		this.historyLoaded = false;

		const socket = createChatSocket(cleanRoom);

		this.socket = socket;

		socket.onopen = async () => {
			/*
			 * Pastikan socket ini masih
			 * merupakan connection aktif.
			 */
			if (this.socket !== socket) {
				return;
			}

			this.connecting = false;
			this.connected = true;

			try {
				const history = await getMessageHistory(cleanRoom);

				/*
				 * User mungkin disconnect
				 * ketika history masih loading.
				 */
				if (this.socket !== socket) {
					return;
				}

				const historyIDs = new Set(
					history.filter((message) => message.id !== undefined).map((message) => message.id)
				);

				const uniquePending = this.pendingEvents.filter(
					(event) => event.id === undefined || !historyIDs.has(event.id)
				);

				this.messages = [...history, ...uniquePending];
			} catch (error) {
				console.error('failed to load history:', error);

				if (this.socket !== socket) {
					return;
				}

				this.messages = [...this.pendingEvents];
			} finally {
				if (this.socket === socket) {
					this.pendingEvents = [];
					this.historyLoaded = true;
				}
			}
		};

		socket.onmessage = (event) => {
			if (this.socket !== socket) {
				return;
			}

			const message: ChatMessage = JSON.parse(event.data);

			this.handleIncomingMessage(message);
		};

		socket.onerror = (error) => {
			console.error('websocket error:', error);

			if (this.socket !== socket) {
				return;
			}

			this.connectionError = 'Failed to connect to the chat server.';

			this.connecting = false;
		};

		socket.onclose = () => {
			if (this.socket !== socket) {
				return;
			}

			this.socket = null;

			this.connected = false;
			this.connecting = false;

			this.onlineUsers = [];
			this.typingUsers = [];

			this.historyLoaded = false;
			this.pendingEvents = [];

			this.stopTypingState();
		};
	}

	private handleIncomingMessage(message: ChatMessage) {
		switch (message.type) {
			case 'users':
				this.onlineUsers = message.users ?? [];

				return;

			case 'typing_start':
				this.handleTypingStart(message);

				return;

			case 'typing_stop':
				this.handleTypingStop(message);

				return;

			case 'message':
				this.removeTypingUser(message.username);

				break;

			case 'user_left':
				this.removeTypingUser(message.username);

				break;
		}

		if (!this.historyLoaded) {
			this.pendingEvents.push(message);

			return;
		}

		this.messages = [...this.messages, message];
	}

	private handleTypingStart(message: ChatMessage) {
		if (!message.username) {
			return;
		}

		if (message.username === this.currentUsername) {
			return;
		}

		if (this.typingUsers.includes(message.username)) {
			return;
		}

		this.typingUsers = [...this.typingUsers, message.username];
	}

	private handleTypingStop(message: ChatMessage) {
		this.removeTypingUser(message.username);
	}

	private removeTypingUser(username?: string) {
		if (!username) return;

		this.typingUsers = this.typingUsers.filter((user) => user !== username);
	}

	sendMessage(content: string): boolean {
		const cleanContent = content.trim();

		if (!cleanContent || !this.socket) {
			return false;
		}

		const sent = sendSocketEvent(this.socket, {
			type: 'message',
			content: cleanContent
		});

		if (!sent) {
			return false;
		}

		this.stopTyping();

		return true;
	}

	handleTyping(content: string) {
		if (!this.socket || this.socket.readyState !== WebSocket.OPEN) {
			return;
		}

		/*
		 * Input kembali kosong.
		 */
		if (!content.trim()) {
			this.stopTyping();

			return;
		}

		/*
		 * typing_start hanya dikirim
		 * sekali per typing session.
		 */
		if (!this.typing) {
			this.typing = true;

			sendSocketEvent(this.socket, {
				type: 'typing_start'
			});
		}

		if (this.typingTimeout) {
			clearTimeout(this.typingTimeout);
		}

		this.typingTimeout = setTimeout(() => {
			this.stopTyping();
		}, 1000);
	}

	private stopTyping() {
		if (this.typingTimeout) {
			clearTimeout(this.typingTimeout);

			this.typingTimeout = null;
		}

		if (this.typing && this.socket && this.socket.readyState === WebSocket.OPEN) {
			sendSocketEvent(this.socket, {
				type: 'typing_stop'
			});
		}

		this.typing = false;
	}

	private stopTypingState() {
		if (this.typingTimeout) {
			clearTimeout(this.typingTimeout);

			this.typingTimeout = null;
		}

		this.typing = false;
	}

	disconnect() {
		this.stopTyping();

		const socket = this.socket;

		this.socket = null;

		if (socket) {
			socket.close();
		}

		this.connected = false;
		this.connecting = false;

		this.onlineUsers = [];
		this.typingUsers = [];

		this.historyLoaded = false;
		this.pendingEvents = [];
	}

	clear() {
		this.disconnect();

		this.messages = [];
		this.connectionError = '';

		this.room = 'general';
		this.currentUsername = '';
	}

	destroy() {
		this.clear();
	}
}

export const chatStore = new ChatStore();
