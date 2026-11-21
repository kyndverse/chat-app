<script lang="ts">
	import { roomStore } from '$lib/stores/room.svelte';
	import { chatStore } from '$lib/stores/chat.svelte';
	import type { UserRole } from '$lib/types/auth';
	import type { Room } from '$lib/types/room';
	import CreateRoomModal from './CreateRoomModal.svelte';
	import Icon from '$lib/components/common/Icon.svelte';

	let {
		username,
		userRole
	}: {
		username: string;
		userRole: UserRole;
	} = $props();

	let createModalOpen = $state(false);
	let searchQuery = $state('');

	const selectRoom = (room: Room) => {
		if (roomStore.selectedRoom?.id === room.id && chatStore.connected) {
			return;
		}

		roomStore.select(room);
		chatStore.connect(room, username);
	};

	let filteredRooms = $derived(
		roomStore.rooms.filter((room) =>
			room.name.toLowerCase().includes(searchQuery.trim().toLowerCase())
		)
	);

	let publicRooms = $derived(filteredRooms.filter((r) => r.type === 'default'));
	let groupRooms = $derived(filteredRooms.filter((r) => r.type === 'group'));
</script>

<aside class="flex h-full flex-col border-r border-slate-200/80 bg-white">
	<!-- Sidebar Header with Actions -->
	<div class="border-b border-slate-100 p-4">
		<div class="mb-3 flex items-center justify-between">
			<div class="flex items-center gap-2">
				<h2 class="font-bold text-slate-900">Channels</h2>
				<span class="rounded-full bg-slate-100 px-2 py-0.5 text-xs font-semibold text-slate-600">
					{roomStore.rooms.length}
				</span>
			</div>

			{#if userRole === 'admin'}
				<button
					type="button"
					class="flex h-7 w-7 items-center justify-center rounded-lg border border-slate-200 text-slate-600 transition hover:border-indigo-300 hover:bg-indigo-50 hover:text-indigo-600"
					title="Create new group"
					onclick={() => (createModalOpen = true)}
				>
					<Icon name="plus" size={15} />
				</button>
			{/if}
		</div>

		<!-- Search Input -->
		<div class="relative">
			<div class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-slate-400">
				<Icon name="search" size={14} />
			</div>
			<input
				type="text"
				placeholder="Filter channels..."
				bind:value={searchQuery}
				class="w-full rounded-xl border border-slate-200 bg-slate-50/70 py-1.5 pr-3 pl-8.5 text-xs text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:ring-1 focus:ring-indigo-500/20 focus:outline-none"
			/>
		</div>
	</div>

	<!-- Room List Section -->
	<div class="min-h-0 flex-1 space-y-4 overflow-y-auto p-2.5">
		<!-- Public / Default Channels -->
		{#if publicRooms.length > 0}
			<div>
				<div class="mb-1.5 px-2 text-[10px] font-bold tracking-wider text-slate-400 uppercase">
					Public Channels
				</div>
				<div class="space-y-0.5">
					{#each publicRooms as room (room.id)}
						{@const isSelected = roomStore.selectedRoom?.id === room.id}
						<button
							type="button"
							class={`group relative flex w-full items-center justify-between rounded-xl px-2.5 py-2 text-left text-xs transition ${
								isSelected
									? 'bg-indigo-50/80 font-bold text-indigo-700 shadow-xs'
									: 'font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900'
							}`}
							onclick={() => selectRoom(room)}
						>
							{#if isSelected}
								<span class="absolute top-2 bottom-2 left-0 w-1 rounded-r-full bg-indigo-600"
								></span>
							{/if}
							<div class="flex min-w-0 items-center gap-2 pl-1">
								<span class={isSelected ? 'text-indigo-600' : 'text-slate-400'}>
									<Icon name="globe" size={14} />
								</span>
								<span class="truncate">{room.name}</span>
							</div>
							<span class="text-[10px] font-medium text-slate-400">Default</span>
						</button>
					{/each}
				</div>
			</div>
		{/if}

		<!-- Group Rooms -->
		{#if groupRooms.length > 0}
			<div>
				<div class="mb-1.5 px-2 text-[10px] font-bold tracking-wider text-slate-400 uppercase">
					Groups
				</div>
				<div class="space-y-0.5">
					{#each groupRooms as room (room.id)}
						{@const isSelected = roomStore.selectedRoom?.id === room.id}
						<button
							type="button"
							class={`group relative flex w-full items-center justify-between rounded-xl px-2.5 py-2 text-left text-xs transition ${
								isSelected
									? 'bg-indigo-50/80 font-bold text-indigo-700 shadow-xs'
									: 'font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900'
							}`}
							onclick={() => selectRoom(room)}
						>
							{#if isSelected}
								<span class="absolute top-2 bottom-2 left-0 w-1 rounded-r-full bg-indigo-600"
								></span>
							{/if}
							<div class="flex min-w-0 items-center gap-2 pl-1">
								<span class={isSelected ? 'text-indigo-600' : 'text-slate-400'}>
									<Icon name="users" size={14} />
								</span>
								<span class="truncate">{room.name}</span>
							</div>
							{#if room.member_role}
								<span
									class={`py-0.2 rounded px-1.5 text-[9px] font-semibold uppercase ${
										room.member_role === 'owner'
											? 'bg-amber-100 text-amber-800'
											: room.member_role === 'admin'
												? 'bg-purple-100 text-purple-800'
												: 'bg-slate-100 text-slate-600'
									}`}
								>
									{room.member_role}
								</span>
							{/if}
						</button>
					{/each}
				</div>
			</div>
		{/if}

		<!-- No results state -->
		{#if filteredRooms.length === 0}
			<div class="px-2 py-8 text-center">
				<p class="text-xs text-slate-400">No channels match "{searchQuery}"</p>
			</div>
		{/if}
	</div>
</aside>

<CreateRoomModal
	open={createModalOpen}
	onclose={() => (createModalOpen = false)}
	oncreated={(room) => {
		roomStore.select(room);
		chatStore.connect(room, username);
	}}
/>
