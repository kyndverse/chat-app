<script lang="ts">
	import ManageMembersModal from './ManageMembersModal.svelte';

	import { chatStore } from '$lib/stores/chat.svelte';
	import { roomStore } from '$lib/stores/room.svelte';

	import type { UserRole } from '$lib/types/auth';

	let {
		username,
		userRole
	}: {
		username: string;
		userRole: UserRole;
	} = $props();

	let manageMembersOpen = $state(false);

	const canManageMembers = $derived(
		roomStore.selectedRoom?.type === 'group' &&
			(userRole === 'admin' ||
				roomStore.selectedRoom?.member_role === 'owner' ||
				roomStore.selectedRoom?.member_role === 'admin')
	);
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
	</div>
</header>

<ManageMembersModal
	open={manageMembersOpen}
	room={roomStore.selectedRoom}
	onclose={() => (manageMembersOpen = false)}
/>
