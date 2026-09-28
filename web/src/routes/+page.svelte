<script lang="ts">
	import { onMount } from 'svelte';

	import AuthForm from '$lib/components/auth/AuthForm.svelte';

	import RoomSelector from '$lib/components/chat/RoomSelector.svelte';
	import ChatView from '$lib/components/chat/ChatView.svelte';

	import { authStore } from '$lib/stores/auth.svelte';
	import { chatStore } from '$lib/stores/chat.svelte';

	onMount(() => {
		void authStore.initialize();

		return () => {
			chatStore.destroy();
		};
	});
</script>

<svelte:head>
	<title>Realtime Chat</title>

	<meta
		name="description"
		content="Realtime desktop chat built with SvelteKit, Tauri and Go"
	/>
</svelte:head>

<main class="min-h-screen bg-gray-100 p-6">
	<div
		class="mx-auto flex w-full max-w-5xl flex-col gap-4"
	>
		

		{#if authStore.loading}
			<section
				class="flex min-h-100 items-center justify-center rounded-2xl bg-white shadow-sm"
			>
				<p
					class="text-sm text-gray-500"
				>
					Checking session...
				</p>
			</section>

		{:else if !authStore.user}
			<AuthForm />

		{:else if !chatStore.connected}
			<RoomSelector
				username={authStore.user.username}
			/>

		{:else}
			<ChatView
				username={authStore.user.username}
			/>
		{/if}
	</div>
</main>