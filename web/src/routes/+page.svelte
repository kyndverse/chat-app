<script lang="ts">
	import { onMount } from 'svelte';

	type ChatMessage = {
		type: 'message' | 'user_joined' | 'user_left' | 'users' | 'typing_start' | 'typing_stop';

		id?: number;
		username?: string;
		content?: string;
		users?: string[];
		created_at?: string;
	};

	type StoredMessage = {
		id: number;
		username: string;
		content: string;
		created_at: string;
	};

	let username = $state('');
	let room = $state('general');
	let content = $state('');

	let socket = $state<WebSocket | null>(null);
	let connected = $state(false);

	let messages = $state<ChatMessage[]>([]);
	let onlineUsers = $state<string[]>([]);
	let typingUsers = $state<string[]>([]);

	let typing = false;
	let typingTimeout: ReturnType<typeof setTimeout> | null = null;

	let historyLoaded = false;

	let pendingEvents: ChatMessage[] = [];

	const connect = () => {
		const cleanUsername = username.trim();
		const cleanRoom = room.trim();

		if (!cleanUsername || !cleanRoom) return;

		socket = new WebSocket(
			`ws://localhost:8080/ws?room=${encodeURIComponent(cleanRoom)}&username=${encodeURIComponent(cleanUsername)}`
		);

		socket.onopen = async () => {
			connected = true;

			messages = [];
			pendingEvents = [];
			historyLoaded = false;

			try {
				const history = await loadHistory(cleanRoom);

				const historyIDs = new Set(
					history.filter((message) => message.id).map((message) => message.id)
				);

				const uniquePendingEvents = pendingEvents.filter(
					(event) => !event.id || !historyIDs.has(event.id)
				);

				messages = [...history, ...uniquePendingEvents];
			} catch (error) {
				console.error('failed to load message history:', error);

				messages = [...pendingEvents];
			} finally {
				pendingEvents = [];
				historyLoaded = true;
			}
		};

		socket.onmessage = (event) => {
			const message: ChatMessage = JSON.parse(event.data);

			switch (message.type) {
				case 'users':
					onlineUsers = message.users ?? [];
					return;

				case 'typing_start':
					if (
						message.username &&
						message.username !== username &&
						!typingUsers.includes(message.username)
					) {
						typingUsers.push(message.username);
					}
					return;

				case 'typing_stop':
					if (message.username) {
						typingUsers = typingUsers.filter((user) => user !== message.username);
					}
					return;
			}

			if (!historyLoaded) {
				pendingEvents.push(message);
				return;
			}

			messages.push(message);
		};

		socket.onclose = () => {
			connected = false;
			socket = null;

			onlineUsers = [];
			typingUsers = [];

			historyLoaded = false;
			pendingEvents = [];

			if (typingTimeout) {
				clearTimeout(typingTimeout);
				typingTimeout = null;
			}

			typing = false;
		};

		socket.onerror = (error) => {
			console.error('websocket error:', error);
		};
	};

	const loadHistory = async (roomName: string): Promise<ChatMessage[]> => {
		const response = await fetch(
			`http://localhost:8080/api/rooms/${encodeURIComponent(roomName)}/messages?limit=50`
		);

		if (!response.ok) {
			throw new Error(`Failed to load history: ${response.status}`);
		}

		const storedMessages: StoredMessage[] = await response.json();

		return storedMessages.map((message) => ({
			type: 'message',
			id: message.id,
			username: message.username,
			content: message.content,
			created_at: message.created_at
		}));
	};

	const sendSocketEvent = (type: string) => {
		if (!socket || socket.readyState !== WebSocket.OPEN) return;

		socket.send(
			JSON.stringify({
				type
			})
		);
	};

	const handleTyping = () => {
		if (!socket || socket.readyState !== WebSocket.OPEN) return;

		if (!content.trim()) {
			if (typing) {
				typing = false;
				sendSocketEvent('typing_stop');
			}

			if (typingTimeout) {
				clearTimeout(typingTimeout);
				typingTimeout = null;
			}

			return;
		}

		if (!typing) {
			typing = true;
			sendSocketEvent('typing_start');
		}

		if (typingTimeout) {
			clearTimeout(typingTimeout);
		}

		typingTimeout = setTimeout(() => {
			typing = false;
			typingTimeout = null;

			sendSocketEvent('typing_stop');
		}, 1000);
	};

	const sendMessage = () => {
		const cleanContent = content.trim();

		if (!cleanContent || !socket || socket.readyState !== WebSocket.OPEN) {
			return;
		}

		socket.send(
			JSON.stringify({
				type: 'message',
				content: cleanContent
			})
		);

		if (typingTimeout) {
			clearTimeout(typingTimeout);
			typingTimeout = null;
		}

		if (typing) {
			typing = false;
			sendSocketEvent('typing_stop');
		}

		content = '';
	};

	const disconnect = () => {
		if (typingTimeout) {
			clearTimeout(typingTimeout);
			typingTimeout = null;
		}

		if (typing) {
			typing = false;
			sendSocketEvent('typing_stop');
		}

		socket?.close();
	};

	onMount(() => {
		return () => {
			if (typingTimeout) {
				clearTimeout(typingTimeout);
			}

			socket?.close();
		};
	});
</script>

<svelte:head>
	<title>Realtime Chat</title>
</svelte:head>

<main class="min-h-screen bg-gray-100 p-6">
	<div class="mx-auto flex w-full max-w-5xl flex-col gap-4">
		{#if !connected}
			<section class="mx-auto w-full max-w-lg rounded-2xl bg-white p-6 shadow-sm">
				<h2 class="mb-5 text-lg font-semibold">Join a room</h2>

				<div class="space-y-4">
					<div class="space-y-1">
						<label for="username" class="text-sm font-medium"> Username </label>

						<input
							id="username"
							class="w-full rounded-xl border border-gray-300 px-3 py-2 outline-none focus:border-black"
							bind:value={username}
							placeholder="John"
						/>
					</div>

					<div class="space-y-1">
						<label for="room" class="text-sm font-medium"> Room </label>

						<input
							id="room"
							class="w-full rounded-xl border border-gray-300 px-3 py-2 outline-none focus:border-black"
							bind:value={room}
							placeholder="general"
						/>
					</div>

					<button
						class="w-full rounded-xl bg-black px-4 py-2.5 font-medium text-white"
						onclick={connect}
					>
						Join Room
					</button>
				</div>
			</section>
		{:else}
			<div class="grid gap-4 lg:grid-cols-[1fr_240px]">
				<section
					class="flex h-[90vh] max-h-187.5 min-h-125 flex-col overflow-hidden rounded-2xl bg-white shadow-sm"
				>
					<header class="shrink-0 border-b border-gray-200 p-4">
						<div class="flex items-center justify-between">
							<div>
								<h2 class="font-semibold">
									#{room}
								</h2>

								<p class="text-sm text-gray-500">
									Connected as {username}
								</p>
							</div>

							<button
								class="rounded-xl border border-gray-300 px-3 py-2 text-sm"
								onclick={disconnect}
							>
								Leave
							</button>
						</div>
					</header>

					<div class="min-h-0 flex-1 overflow-y-auto p-5">
						<div class="space-y-4">
							{#if messages.length === 0}
								<div class="flex min-h-40 items-center justify-center">
									<p class="text-sm text-gray-400">No messages yet</p>
								</div>
							{/if}

							{#each messages as message (message)}
								{#if message.type === 'message'}
									<div
										class={`flex ${
											message.username === username ? 'justify-end' : 'justify-start'
										}`}
									>
										<div
											class={`max-w-[75%] rounded-2xl px-4 py-3 ${
												message.username === username ? 'bg-black text-white' : 'bg-gray-100'
											}`}
										>
											<p
												class={`mb-1 text-xs font-semibold ${
													message.username === username ? 'text-gray-300' : 'text-gray-500'
												}`}
											>
												{message.username}
											</p>

											<p class="text-sm wrap-break-word">
												{message.content}
											</p>

											{#if message.created_at}
												<p
													class={`mt-1 text-right text-[10px] ${
														message.username === username ? 'text-gray-400' : 'text-gray-500'
													}`}
												>
													{new Date(message.created_at).toLocaleTimeString([], {
														hour: '2-digit',
														minute: '2-digit'
													})}
												</p>
											{/if}
										</div>
									</div>
								{:else if message.type === 'user_joined'}
									<div class="text-center">
										<p class="text-xs text-gray-400">
											{message.username} joined the room
										</p>
									</div>
								{:else if message.type === 'user_left'}
									<div class="text-center">
										<p class="text-xs text-gray-400">
											{message.username} left the room
										</p>
									</div>
								{/if}
							{/each}
						</div>
					</div>

					<div class="min-h-7 shrink-0 px-5">
						{#if typingUsers.length > 0}
							<p class="text-sm text-gray-500">
								{typingUsers.join(', ')}
								{typingUsers.length === 1 ? 'is' : 'are'}
								typing...
							</p>
						{/if}
					</div>

					<form
						class="flex shrink-0 gap-2 border-t border-gray-200 p-4"
						onsubmit={(event) => {
							event.preventDefault();
							sendMessage();
						}}
					>
						<input
							class="flex-1 rounded-xl border border-gray-300 px-4 py-2 outline-none focus:border-black"
							bind:value={content}
							oninput={handleTyping}
							placeholder="Type a message..."
							autocomplete="off"
						/>

						<button
							class="rounded-xl bg-black px-5 py-2 font-medium text-white disabled:cursor-not-allowed disabled:opacity-40"
							type="submit"
							disabled={!content.trim()}
						>
							Send
						</button>
					</form>
				</section>

				<aside class="h-fit max-h-[75vh] overflow-y-auto rounded-2xl bg-white p-5 shadow-sm">
					<div class="mb-4 flex items-center justify-between">
						<h2 class="font-semibold">Online</h2>

						<span class="rounded-full bg-gray-100 px-2 py-1 text-xs">
							{onlineUsers.length}
						</span>
					</div>

					<div class="space-y-3">
						{#each onlineUsers as user (user)}
							<div class="flex items-center gap-3">
								<div class="h-2.5 w-2.5 rounded-full bg-green-500"></div>

								<div class="min-w-0">
									<p class="truncate text-sm font-medium">
										{user}
									</p>

									{#if user === username}
										<p class="text-xs text-gray-400">You</p>
									{/if}
								</div>
							</div>
						{/each}
					</div>
				</aside>
			</div>
		{/if}
	</div>
</main>
