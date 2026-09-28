<script lang="ts">
	import { chatStore } from '$lib/stores/chat.svelte';

	let content = $state('');

	const send = () => {
		const sent =
			chatStore.sendMessage(
				content
			);

		if (sent) {
			content = '';
		}
	};
</script>

<div
	class="min-h-7 shrink-0 px-5"
>
	{#if chatStore.typingUsers.length > 0}
		<p class="text-sm text-gray-500">
			{chatStore.typingUsers.join(', ')}

			{chatStore.typingUsers.length === 1
				? 'is'
				: 'are'}

			typing...
		</p>
	{/if}
</div>

<form
	class="flex shrink-0 gap-2 border-t border-gray-200 p-4"
	onsubmit={(event) => {
		event.preventDefault();

		send();
	}}
>
	<input
		class="flex-1 rounded-xl border border-gray-300 px-4 py-2 outline-none transition focus:border-black"
		bind:value={content}
		oninput={() =>
			chatStore.handleTyping(
				content
			)}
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