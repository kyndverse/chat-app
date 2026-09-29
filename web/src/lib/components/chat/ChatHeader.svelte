<script lang="ts">
	import ManageMembersModal from './ManageMembersModal.svelte';

	import { chatStore } from '$lib/stores/chat.svelte';
	import { roomStore } from '$lib/stores/room.svelte';

	import type { UserRole } from '$lib/types/auth';
	import { leaveRoom } from '$lib/services/room.service';

	let {
		username,
		userRole
	}: {
		username: string;
		userRole: UserRole;
	} = $props();

	let manageMembersOpen = $state(false);

	let leaving = $state(false);

	let error = $state('');

	const canLeave = $derived(
		roomStore.selectedRoom?.type === 'group' && roomStore.selectedRoom?.member_role !== 'owner'
	);

	const canManageMembers = $derived(
		roomStore.selectedRoom?.type === 'group' &&
			(userRole === 'admin' ||
				roomStore.selectedRoom?.member_role === 'owner' ||
				roomStore.selectedRoom?.member_role === 'admin')
	);

	const leaveCurrentRoom = async () => {
		const room = roomStore.selectedRoom;

		if (!room) return;

		leaving = true;
		error = '';

		try {
			await leaveRoom(room.id);

			roomStore.remove(room.id);

			const nextRoom = roomStore.selectedRoom;

			if (nextRoom) {
				chatStore.connect(nextRoom, username);
			} else {
				chatStore.clear();
			}
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to leave room';
		} finally {
			leaving = false;
		}
	};
</script>

<header class="shrink-0 border-b border-gray-200 p-4">
	<div class="flex items-center justify-between">
		<div>
			<h2 class="font-semibold">
				# {chatStore.roomName}
			</h2>

			<p class="text-sm text-gray-500">
				Connected as {username}
			</p>
		</div>

		{#if canManageMembers}
			<button
				type="button"
				class="rounded-xl border border-gray-300 px-3 py-2 text-sm hover:bg-gray-50"
				onclick={() => (manageMembersOpen = true)}
			>
				Manage Members
			</button>
		{/if}

		{#if canLeave}
			<button
				type="button"
				class="rounded-xl border border-red-200 px-3 py-2 text-sm text-red-600 hover:bg-red-50 disabled:opacity-50"
				disabled={leaving}
				onclick={() => void leaveCurrentRoom()}
			>
				{leaving ? 'Leaving...' : 'Leave Group'}
			</button>
		{/if}

		{#if error}
			<p>{error}</p>
		{/if}
	</div>
</header>

<ManageMembersModal
	open={manageMembersOpen}
	room={roomStore.selectedRoom}
	onclose={() => (manageMembersOpen = false)}
/>
