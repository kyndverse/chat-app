<script lang="ts">
	import logo from '$lib/assets/mi_logo.png';

	import { onMount } from 'svelte';

	import AuthForm from '$lib/components/auth/AuthForm.svelte';

	import ChatView from '$lib/components/chat/ChatView.svelte';

	import { authStore } from '$lib/stores/auth.svelte';
	import { chatStore } from '$lib/stores/chat.svelte';
	import { roomStore } from '$lib/stores/room.svelte';

	let initializedUserID: number | null = null;

	const logout = async () => {
		chatStore.clear();
		roomStore.clear();

		try {
			await authStore.logout();

			initializedUserID = null;
		} catch (error) {
			console.error('logout failed:', error);
		}
	};

	onMount(() => {
		void authStore.initialize();

		return () => {
			chatStore.destroy();
			roomStore.clear();
		};
	});

	const initializeRooms = async (username: string) => {
		await roomStore.load();

		const room = roomStore.selectedRoom;

		if (!room) {
			return;
		}

		/*
		 * General otomatis dipilih oleh RoomStore.
		 */
		chatStore.connect(room, username);
	};

	$effect(() => {
		const user = authStore.user;

		if (!user) {
			if (initializedUserID !== null) {
				chatStore.clear();
				roomStore.clear();

				initializedUserID = null;
			}

			return;
		}

		if (initializedUserID === user.id) {
			return;
		}

		initializedUserID = user.id;

		void initializeRooms(user.username);
	});
</script>

<svelte:head>
	<title>Realtime Chat</title>

	<meta name="description" content="Realtime desktop chat built with SvelteKit, Tauri and Go" />
</svelte:head>

<main class="min-h-screen bg-gray-100 p-6">
	<div class="mx-auto flex w-full max-w-5xl flex-col gap-4">
		<header class="flex items-center justify-between rounded-2xl bg-white p-5 shadow-sm">
			<div class="flex items-center gap-4">
				<img src={logo} alt="logo" class="h-8 w-8 rounded-full" />
				<p class="text-md font-semibold">Chat App</p>
			</div>

			{#if authStore.user}
				<div class="flex items-center gap-4">
					<div class="text-right">
						<p class="text-sm font-medium">
							{authStore.user.username}
						</p>

						<p class="text-xs text-gray-400">Authenticated</p>
					</div>

					<button
						type="button"
						class="rounded-xl border border-gray-300 px-3 py-2 text-sm transition hover:bg-gray-50 disabled:opacity-50"
						onclick={() => void logout()}
						disabled={authStore.loggingOut}
					>
						{authStore.loggingOut ? 'Logging out...' : 'Logout'}
					</button>
				</div>
			{/if}
		</header>

		{#if authStore.loading}
			<section class="flex min-h-100 items-center justify-center rounded-2xl bg-white shadow-sm">
				<p class="text-sm text-gray-500">Checking session...</p>
			</section>
		{:else if !authStore.user}
			<AuthForm />
		{:else if roomStore.loading}
			<section class="flex min-h-100 items-center justify-center rounded-2xl bg-white shadow-sm">
				<p class="text-sm text-gray-500">Loading rooms...</p>
			</section>
		{:else if roomStore.error}
			<section class="rounded-2xl bg-white p-6 shadow-sm">
				<p class="text-sm text-red-600">
					{roomStore.error}
				</p>
			</section>
		{:else if !roomStore.selectedRoom}
			<section class="rounded-2xl bg-white p-6 shadow-sm">
				<p class="text-sm text-gray-500">No rooms available.</p>
			</section>
		{:else}
			<ChatView username={authStore.user.username} userRole={authStore.user.role} />
		{/if}
	</div>
</main>
