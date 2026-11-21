<script lang="ts">
	import { chatStore } from '$lib/stores/chat.svelte';
	import Avatar from '$lib/components/common/Avatar.svelte';
	import Icon from '$lib/components/common/Icon.svelte';

	let {
		currentUsername
	}: {
		currentUsername: string;
	} = $props();

	let searchQuery = $state('');

	let filteredUsers = $derived(
		chatStore.onlineUsers.filter((user) =>
			user.toLowerCase().includes(searchQuery.trim().toLowerCase())
		)
	);
</script>

<aside class="flex h-full flex-col border-l border-slate-200/80 bg-white">
	<!-- Header -->
	<div class="border-b border-slate-100 p-4">
		<div class="mb-3 flex items-center justify-between">
			<div class="flex items-center gap-2">
				<span class="relative flex h-2 w-2">
					<span
						class="absolute inline-flex h-full w-full animate-ping rounded-full bg-emerald-400 opacity-75"
					></span>
					<span class="relative inline-flex h-2 w-2 rounded-full bg-emerald-500"></span>
				</span>
				<h2 class="font-bold text-slate-900">Online</h2>
			</div>

			<span class="rounded-full bg-emerald-50 px-2 py-0.5 text-xs font-semibold text-emerald-700">
				{chatStore.onlineUsers.length}
			</span>
		</div>

		{#if chatStore.onlineUsers.length > 5}
			<!-- Quick search for users when list is longer -->
			<div class="relative">
				<div class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-slate-400">
					<Icon name="search" size={13} />
				</div>
				<input
					type="text"
					placeholder="Search online..."
					bind:value={searchQuery}
					class="w-full rounded-xl border border-slate-200 bg-slate-50/70 py-1.5 pr-3 pl-8 text-xs text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:ring-1 focus:ring-indigo-500/20 focus:outline-none"
				/>
			</div>
		{/if}
	</div>

	<!-- User List -->
	<div class="min-h-0 flex-1 overflow-y-auto p-2.5">
		{#if filteredUsers.length === 0}
			<div class="px-2 py-8 text-center">
				<p class="text-xs text-slate-400">No users online</p>
			</div>
		{:else}
			<div class="space-y-1">
				{#each filteredUsers as user (user)}
					{@const isSelf = user === currentUsername}
					<div
						class={`flex items-center justify-between rounded-xl p-2 transition ${
							isSelf ? 'bg-indigo-50/50' : 'hover:bg-slate-50'
						}`}
					>
						<div class="flex min-w-0 items-center gap-2.5">
							<Avatar username={user} size="sm" showStatus={true} online={true} />
							<div class="min-w-0">
								<p class="truncate text-xs font-semibold text-slate-800">
									{user}
								</p>
								<p class="text-[10px] text-slate-400">Active now</p>
							</div>
						</div>

						{#if isSelf}
							<span
								class="rounded-full bg-indigo-100 px-2 py-0.5 text-[10px] font-bold text-indigo-700"
							>
								You
							</span>
						{/if}
					</div>
				{/each}
			</div>
		{/if}
	</div>
</aside>
