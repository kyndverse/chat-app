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
	<div>
		<h2 class="font-semibold">
			# {chatStore.roomName}
		</h2>

		<p class="text-sm text-gray-500">
			Connected as {username}
		</p>
	</div>
</header>