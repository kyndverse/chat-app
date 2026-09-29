<script lang="ts">
	import { roomStore } from '$lib/stores/room.svelte';
	import { chatStore } from '$lib/stores/chat.svelte';

	import type { UserRole } from '$lib/types/auth';
	import type { Room } from '$lib/types/room';
	import CreateRoomModal from './CreateRoomModal.svelte';

	let {
		username,
		userRole
	}: {
		username: string;
		userRole: UserRole;
	} = $props();

	let createModalOpen = $state(false);

	const selectRoom = (room: Room) => {
		if (roomStore.selectedRoom?.id === room.id && chatStore.connected) {
			return;
		}

		roomStore.select(room);

		chatStore.connect(room, username);
	};
</script>

<aside
	class="flex h-[75vh] max-h-187.5 min-h-125 flex-col overflow-hidden rounded-2xl bg-white shadow-sm"
>
	<header class="border-b border-gray-200 p-4">
		<div class="flex items-center justify-between">
			<div>
				<h2 class="font-semibold">Rooms</h2>

				<p class="text-xs text-gray-400">
					{roomStore.rooms.length} available
				</p>
			</div>

			{#if userRole === 'admin'}
				<button
					type="button"
					class="rounded-lg border border-gray-300 px-2 py-1 text-sm hover:bg-gray-50"
					title="Create group"
					onclick={() => createModalOpen = true}
				>
					+
				</button>
			{/if}
		</div>
	</header>

	<div class="min-h-0 flex-1 overflow-y-auto p-2">
		<div class="space-y-1">
			{#each roomStore.rooms as room (room.id)}
				<button
					type="button"
					class={`w-full rounded-xl px-3 py-2 text-left text-sm transition ${
						roomStore.selectedRoom?.id === room.id ? 'bg-black text-white' : 'hover:bg-gray-100'
					}`}
					onclick={() => selectRoom(room)}
				>
					<div class="flex items-center gap-2">
						<span> # </span>

						<span class="truncate font-medium">
							{room.name}
						</span>
					</div>

					{#if room.type === 'default'}
						<p
							class={`mt-0.5 pl-4 text-[10px] ${
								roomStore.selectedRoom?.id === room.id ? 'text-gray-300' : 'text-gray-400'
							}`}
						>
							Default room
						</p>
					{/if}
				</button>
			{/each}
		</div>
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
