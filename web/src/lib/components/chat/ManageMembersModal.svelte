<script lang="ts">
	import { addRoomMember, getRoomMembers } from '$lib/services/room.service';

	import type { Room, RoomMember } from '$lib/types/room';
	import { removeRoomMember } from '$lib/services/room.service';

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
		}
	});

	const addMember = async () => {
		if (!room) return;

		const value = username.trim();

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
</script>

{#if open && room}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
		<div
			class="flex max-h-[80vh] w-full max-w-md flex-col overflow-hidden rounded-2xl bg-white shadow-xl"
		>
			<header class="flex items-start justify-between border-b border-gray-200 p-5">
				<div>
					<h2 class="font-semibold">Manage Members</h2>

					<p class="text-sm text-gray-500">
						# {room.name}
					</p>
				</div>

				<button type="button" class="rounded-lg px-2 py-1 hover:bg-gray-100" onclick={close}>
					✕
				</button>
			</header>

			<div class="min-h-0 flex-1 overflow-y-auto p-5">
				<h3 class="mb-3 text-sm font-medium">Members</h3>

				{#if loading}
					<p class="text-sm text-gray-500">Loading members...</p>
				{:else if members.length === 0}
					<p class="text-sm text-gray-500">No members.</p>
				{:else}
					<div class="space-y-2">
						{#each members as member (member.username)}
							<div
								class="flex items-center justify-between rounded-xl border border-gray-200 px-3 py-2"
							>
								<div>
									<p class="text-sm font-medium">
										{member.username}
									</p>

									<p class="text-xs text-gray-400">
										{member.role}
									</p>
								</div>

								{#if member.role !== 'owner'}
									<button
										type="button"
										class="text-xs text-red-600 hover:underline disabled:opacity-50"
										disabled={removingUserID === member.user_id}
										onclick={() => void removeMember(member)}
									>
										{removingUserID === member.user_id ? 'Removing...' : 'Remove'}
									</button>
								{/if}
							</div>
						{/each}
					</div>
				{/if}

				<div class="my-5 border-t border-gray-200"></div>

				<h3 class="mb-3 text-sm font-medium">Add member</h3>

				<form
					class="flex gap-2"
					onsubmit={(event) => {
						event.preventDefault();

						void addMember();
					}}
				>
					<input
						type="text"
						placeholder="username"
						bind:value={username}
						class="min-w-0 flex-1 rounded-xl border border-gray-300 px-3 py-2 text-sm outline-none focus:border-black"
					/>

					<button
						type="submit"
						disabled={adding || !username.trim()}
						class="rounded-xl bg-black px-4 py-2 text-sm text-white disabled:opacity-50"
					>
						{adding ? 'Adding...' : 'Add'}
					</button>
				</form>

				{#if error}
					<p class="mt-3 text-sm text-red-600">
						{error}
					</p>
				{/if}
			</div>
		</div>
	</div>
{/if}
