<script lang="ts">
	import { chatStore } from '$lib/stores/chat.svelte';

	let {
		username
	}: {
		username: string;
	} = $props();
</script>

<header
	class="shrink-0 border-b border-gray-200 p-4"
>
	<div
		class="flex items-center justify-between"
	>
		<div>
			<h2 class="font-semibold">
				#{chatStore.room}
			</h2>

			<p class="text-sm text-gray-500">
				Connected as {username}
			</p>
		</div>

		<button
			class="rounded-xl border border-gray-300 px-3 py-2 text-sm transition hover:bg-gray-50"
			onclick={() =>
				chatStore.disconnect()}
		>
			Leave Room
		</button>
	</div>
</header>