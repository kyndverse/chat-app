<script lang="ts">
	import type {
		ChatMessage
	} from '$lib/types/chat';

	let {
		message,
		currentUsername
	}: {
		message: ChatMessage;
		currentUsername: string;
	} = $props();

	let ownMessage = $derived(
		message.username ===
			currentUsername
	);
</script>

<div
	class={`flex ${
		ownMessage
			? 'justify-end'
			: 'justify-start'
	}`}
>
	<div
		class={`max-w-[75%] rounded-2xl px-4 py-3 ${
			ownMessage
				? 'bg-black text-white'
				: 'bg-gray-100 text-black'
		}`}
	>
		<p
			class={`mb-1 text-xs font-semibold ${
				ownMessage
					? 'text-gray-300'
					: 'text-gray-500'
			}`}
		>
			{message.username}
		</p>

		<p class="wrap-break-word text-sm">
			{message.content}
		</p>

		{#if message.created_at}
			<p
				class={`mt-1 text-right text-[10px] ${
					ownMessage
						? 'text-gray-400'
						: 'text-gray-500'
				}`}
			>
				{new Date(
					message.created_at
				).toLocaleTimeString(
					[],
					{
						hour: '2-digit',
						minute: '2-digit'
					}
				)}
			</p>
		{/if}
	</div>
</div>