<script lang="ts">
	import ManageMembersModal from './ManageMembersModal.svelte';
	import { chatStore } from '$lib/stores/chat.svelte';
	import { roomStore } from '$lib/stores/room.svelte';
	import type { UserRole } from '$lib/types/auth';
	import { leaveRoom } from '$lib/services/room.service';
	import Icon from '$lib/components/common/Icon.svelte';

	let {
		username,
		userRole,
		showOnlineUsers = true,
		ontoggleOnlineUsers
	}: {
		username: string;
		userRole: UserRole;
		showOnlineUsers?: boolean;
		ontoggleOnlineUsers?: () => void;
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

		if (!confirm(`Are you sure you want to leave #${room.name}?`)) {
			return;
		}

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

<header class="shrink-0 border-b border-slate-200/80 bg-white px-5 py-3.5">
	<div class="flex items-center justify-between gap-3">
		<!-- Channel Info -->
		<div class="flex min-w-0 items-center gap-3">
			<div
				class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-slate-100 text-slate-700"
			>
				{#if roomStore.selectedRoom?.type === 'group'}
					<Icon name="users" size={19} />
				{:else}
					<Icon name="hash" size={19} />
				{/if}
			</div>

			<div class="min-w-0">
				<div class="flex items-center gap-2">
					<h2 class="truncate font-bold text-slate-900">
						{chatStore.roomName || 'Select a channel'}
					</h2>
					{#if roomStore.selectedRoom?.type === 'default'}
						<span
							class="rounded-md bg-slate-100 px-1.5 py-0.5 text-[10px] font-semibold text-slate-600"
						>
							Default
						</span>
					{:else if roomStore.selectedRoom?.member_role}
						<span
							class="rounded-md bg-indigo-50 px-1.5 py-0.5 text-[10px] font-semibold text-indigo-700"
						>
							{roomStore.selectedRoom.member_role}
						</span>
					{/if}
				</div>

				<!-- Status subtitle -->
				<div class="flex items-center gap-2 text-xs text-slate-500">
					{#if chatStore.connecting}
						<span class="flex items-center gap-1.5 text-amber-600">
							<span class="h-1.5 w-1.5 animate-ping rounded-full bg-amber-500"></span>
							<span>Connecting...</span>
						</span>
					{:else if chatStore.connected}
						<span class="flex items-center gap-1.5 text-emerald-600">
							<span class="h-1.5 w-1.5 rounded-full bg-emerald-500"></span>
							<span>{chatStore.onlineUsers.length} online</span>
						</span>
					{:else if chatStore.connectionError}
						<span class="flex items-center gap-1.5 text-red-500">
							<span class="h-1.5 w-1.5 rounded-full bg-red-500"></span>
							<span>Disconnected</span>
						</span>
					{/if}
				</div>
			</div>
		</div>

		<!-- Action Buttons -->
		<div class="flex shrink-0 items-center gap-2">
			{#if canManageMembers}
				<button
					type="button"
					class="flex items-center gap-1.5 rounded-xl border border-slate-200 bg-white px-3 py-1.5 text-xs font-semibold text-slate-700 shadow-xs transition hover:bg-slate-50 hover:text-slate-900"
					onclick={() => (manageMembersOpen = true)}
					title="Manage Members"
				>
					<Icon name="users" size={14} />
					<span class="hidden sm:inline">Members</span>
				</button>
			{/if}

			{#if canLeave}
				<button
					type="button"
					class="flex items-center gap-1.5 rounded-xl border border-rose-200 bg-white px-3 py-1.5 text-xs font-semibold text-rose-600 shadow-xs transition hover:border-rose-300 hover:bg-rose-50 disabled:opacity-50"
					disabled={leaving}
					onclick={() => void leaveCurrentRoom()}
					title="Leave Group"
				>
					<Icon name="leave" size={14} />
					<span class="hidden sm:inline">{leaving ? 'Leaving...' : 'Leave'}</span>
				</button>
			{/if}

			{#if ontoggleOnlineUsers}
				<button
					type="button"
					aria-label={showOnlineUsers ? 'Hide online users' : 'Show online users'}
					class={`flex items-center gap-1.5 rounded-xl border px-3 py-1.5 text-xs font-semibold transition ${
						showOnlineUsers
							? 'border-indigo-200 bg-indigo-50 text-indigo-700'
							: 'border-slate-200 bg-white text-slate-700 hover:bg-slate-50'
					}`}
					onclick={ontoggleOnlineUsers}
					title="Toggle Online Users"
				>
					<Icon name="users" size={14} />
					<span>{chatStore.onlineUsers.length}</span>
				</button>
			{/if}
		</div>
	</div>

	{#if error}
		<div class="mt-2 text-xs font-medium text-rose-600">
			{error}
		</div>
	{/if}
</header>

<ManageMembersModal
	open={manageMembersOpen}
	room={roomStore.selectedRoom}
	onclose={() => (manageMembersOpen = false)}
/>
