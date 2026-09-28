<script lang="ts">
	import { tick } from 'svelte';

	import MessageBubble from './MessageBubble.svelte';

	import { chatStore } from '$lib/stores/chat.svelte';

	let {
		currentUsername
	}: {
		currentUsername: string;
	} = $props();

	let container:
		HTMLDivElement | null = null;

	const scrollToBottom = async () => {
		await tick();

		if (!container) return;

		container.scrollTop =
			container.scrollHeight;
	};

	$effect(() => {
		/*
		 * Membuat effect depend pada
		 * jumlah message.
		 */
		// eslint-disable-next-line @typescript-eslint/no-unused-expressions
		chatStore.messages.length;

		void scrollToBottom();
	});
</script>

<div
	bind:this={container}
	class="min-h-0 flex-1 overflow-y-auto p-5"
>
	<div class="space-y-4">
		{#if chatStore.messages.length === 0}
			<div
				class="flex min-h-40 items-center justify-center"
			>
				<p
					class="text-sm text-gray-400"
				>
					No messages yet
				</p>
			</div>
		{/if}

		{#each chatStore.messages as message (message)}
			{#if message.type === 'message'}
				<MessageBubble
					{message}
					{currentUsername}
				/>

			{:else if message.type === 'user_joined'}
				<div class="text-center">
					<p
						class="text-xs text-gray-400"
					>
						{message.username}
						joined the room
					</p>
				</div>

			{:else if message.type === 'user_left'}
				<div class="text-center">
					<p
						class="text-xs text-gray-400"
					>
						{message.username}
						left the room
					</p>
				</div>
			{/if}
		{/each}
	</div>
</div>