<script lang="ts">
	import { chatStore } from '$lib/stores/chat.svelte';

	let {
		currentUsername
	}: {
		currentUsername: string;
	} = $props();
</script>

<aside
	class="h-fit max-h-[75vh] overflow-y-auto rounded-2xl bg-white p-5 shadow-sm"
>
	<div
		class="mb-4 flex items-center justify-between"
	>
		<h2 class="font-semibold">
			Online
		</h2>

		<span
			class="rounded-full bg-gray-100 px-2 py-1 text-xs"
		>
			{chatStore.onlineUsers.length}
		</span>
	</div>

	<div class="space-y-3">
		{#each chatStore.onlineUsers as user (user)}
			<div
				class="flex items-center gap-3"
			>
				<div
					class="h-2.5 w-2.5 shrink-0 rounded-full bg-green-500"
				></div>

				<div class="min-w-0">
					<p
						class="truncate text-sm font-medium"
					>
						{user}
					</p>

					{#if user === currentUsername}
						<p
							class="text-xs text-gray-400"
						>
							You
						</p>
					{/if}
				</div>
			</div>
		{/each}
	</div>
</aside>