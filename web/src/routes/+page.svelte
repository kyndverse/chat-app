<script lang="ts">
	import logo from '$lib/assets/mi_logo.png';

	import { onMount } from 'svelte';

	import AuthForm from '$lib/components/auth/AuthForm.svelte';

	import RoomSelector from '$lib/components/chat/RoomSelector.svelte';
	import ChatView from '$lib/components/chat/ChatView.svelte';

	import { authStore } from '$lib/stores/auth.svelte';
	import { chatStore } from '$lib/stores/chat.svelte';

	const logout = async () => {
		/*
		Tutup realtime connection dulu.
	*/
		chatStore.clear();

		try {
			await authStore.logout();
		} catch (error) {
			console.error('logout failed:', error);
		}
	};

	onMount(() => {
		void authStore.initialize();

		return () => {
			chatStore.destroy();
		};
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
		{:else if !chatStore.connected}
			<RoomSelector username={authStore.user.username} />
		{:else}
			<ChatView username={authStore.user.username} />
		{/if}
	</div>
</main>
