<script lang="ts">
	import { addRoomMember, getRoomMembers, removeRoomMember } from '$lib/services/room.service';
	import type { Room, RoomMember } from '$lib/types/room';
	import Avatar from '$lib/components/common/Avatar.svelte';
	import Icon from '$lib/components/common/Icon.svelte';

	let {
		open,
		room,
		onclose
	}: {
		open: boolean;
		room: Room | null;
		onclose: () => void;
	} = $props();

	let members = $state<RoomMember[]>([]);
	let username = $state('');
	let memberFilter = $state('');

	let loading = $state(false);
	let adding = $state(false);
	let error = $state('');
	let loadedRoomID = $state<number | null>(null);
	let removingUserID = $state<number | null>(null);

	const loadMembers = async () => {
		if (!room) return;
		loading = true;
		error = '';

		try {
			members = await getRoomMembers(room.id);
			loadedRoomID = room.id;
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to load members';
		} finally {
			loading = false;
		}
	};

	$effect(() => {
		if (open && room && loadedRoomID !== room.id) {
			void loadMembers();
		}

		if (!open) {
			loadedRoomID = null;
			username = '';
			memberFilter = '';
		}
	});

	const addMember = async () => {
		if (!room) return;
		const value = username.trim().toLowerCase();
		if (!value) {
			error = 'Username is required';
			return;
		}

		adding = true;
		error = '';

		try {
			const member = await addRoomMember(room.id, value);
			members = [...members, member];
			username = '';
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to add member';
		} finally {
			adding = false;
		}
	};

	const removeMember = async (member: RoomMember) => {
		if (!room) return;
		if (!confirm(`Remove ${member.username} from #${room.name}?`)) {
			return;
		}

		removingUserID = member.user_id;
		error = '';

		try {
			await removeRoomMember(room.id, member.user_id);
			members = members.filter((item) => item.user_id !== member.user_id);
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to remove member';
		} finally {
			removingUserID = null;
		}
	};

	const close = () => {
		if (adding) return;
		username = '';
		error = '';
		onclose();
	};

	let filteredMembers = $derived(
		members.filter((m) => m.username.toLowerCase().includes(memberFilter.trim().toLowerCase()))
	);
</script>

{#if open && room}
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs"
		onclick={(e) => {
			if (e.target === e.currentTarget) close();
		}}
		onkeydown={(e) => {
			if (e.key === 'Escape') close();
		}}
		role="dialog"
		aria-modal="true"
		tabindex="-1"
	>
		<div
			class="flex max-h-[85vh] w-full max-w-md flex-col overflow-hidden rounded-3xl border border-slate-200/80 bg-white shadow-2xl"
		>
			<!-- Header -->
			<header class="flex items-start justify-between border-b border-slate-100 p-5">
				<div class="flex items-center gap-3">
					<div
						class="flex h-10 w-10 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600"
					>
						<Icon name="users" size={20} />
					</div>
					<div>
						<h2 class="text-base font-bold text-slate-900">Manage Members</h2>
						<p class="text-xs text-slate-500">#{room.name}</p>
					</div>
				</div>

				<button
					type="button"
					aria-label="Close dialog"
					class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-100 hover:text-slate-700"
					onclick={close}
				>
					<Icon name="close" size={16} />
				</button>
			</header>

			<div class="min-h-0 flex-1 overflow-y-auto p-5">
				<!-- Add Member Section -->
				<div class="mb-5">
					<h3 class="mb-2 text-xs font-semibold tracking-wider text-slate-600 uppercase">
						Add New Member
					</h3>
					<form
						class="flex gap-2"
						onsubmit={(event) => {
							event.preventDefault();
							void addMember();
						}}
					>
						<div class="relative min-w-0 flex-1">
							<div
								class="pointer-events-none absolute top-1/2 left-3 -translate-y-1/2 text-slate-400"
							>
								<Icon name="user" size={15} />
							</div>
							<input
								type="text"
								placeholder="Enter username"
								bind:value={username}
								class="w-full rounded-xl border border-slate-300 bg-slate-50/50 py-2 pr-3 pl-8.5 text-xs text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:ring-1 focus:ring-indigo-500/20 focus:outline-none"
								disabled={adding}
							/>
						</div>

						<button
							type="submit"
							disabled={adding || !username.trim()}
							class="flex items-center gap-1.5 rounded-xl bg-indigo-600 px-4 py-2 text-xs font-semibold text-white shadow-xs transition hover:bg-indigo-500 disabled:opacity-50"
						>
							{#if adding}
								<span
									class="h-3 w-3 animate-spin rounded-full border-2 border-white border-t-transparent"
								></span>
								<span>Adding...</span>
							{:else}
								<Icon name="plus" size={14} />
								<span>Add</span>
							{/if}
						</button>
					</form>
				</div>

				{#if error}
					<div
						class="mb-4 flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 p-3 text-xs text-red-700"
					>
						<Icon name="info" size={15} class="shrink-0 text-red-500" />
						<span>{error}</span>
					</div>
				{/if}

				<!-- Members List Section -->
				<div>
					<div class="mb-2 flex items-center justify-between">
						<h3 class="text-xs font-semibold tracking-wider text-slate-600 uppercase">
							Members ({members.length})
						</h3>

						{#if members.length > 4}
							<input
								type="text"
								placeholder="Filter..."
								bind:value={memberFilter}
								class="rounded-lg border border-slate-200 px-2 py-1 text-[11px] outline-none focus:border-indigo-500"
							/>
						{/if}
					</div>

					{#if loading}
						<div class="py-6 text-center text-xs text-slate-400">Loading members...</div>
					{:else if members.length === 0}
						<div class="py-6 text-center text-xs text-slate-400">No members found.</div>
					{:else}
						<div class="max-h-56 space-y-1.5 overflow-y-auto">
							{#each filteredMembers as member (member.username)}
								<div
									class="flex items-center justify-between rounded-xl border border-slate-100 bg-slate-50/50 p-2.5"
								>
									<div class="flex min-w-0 items-center gap-2.5">
										<Avatar username={member.username} size="sm" />
										<div class="min-w-0">
											<p class="truncate text-xs font-semibold text-slate-800">
												{member.username}
											</p>
											<span
												class={`py-0.2 inline-block rounded px-1.5 text-[9px] font-semibold uppercase ${
													member.role === 'owner'
														? 'bg-amber-100 text-amber-800'
														: member.role === 'admin'
															? 'bg-purple-100 text-purple-800'
															: 'bg-slate-200 text-slate-700'
												}`}
											>
												{member.role}
											</span>
										</div>
									</div>

									{#if member.role !== 'owner'}
										<button
											type="button"
											class="flex h-7 w-7 items-center justify-center rounded-lg text-slate-400 transition hover:bg-rose-50 hover:text-rose-600 disabled:opacity-50"
											disabled={removingUserID === member.user_id}
											onclick={() => void removeMember(member)}
											title="Remove member"
										>
											{#if removingUserID === member.user_id}
												<span
													class="h-3 w-3 animate-spin rounded-full border-2 border-rose-600 border-t-transparent"
												></span>
											{:else}
												<Icon name="trash" size={14} />
											{/if}
										</button>
									{/if}
								</div>
							{/each}
						</div>
					{/if}
				</div>
			</div>
		</div>
	</div>
{/if}
