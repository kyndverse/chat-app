<script lang="ts">
	import { roomStore } from '$lib/stores/room.svelte';
	import type { Room } from '$lib/types/room';

	let {
		open,
		onclose,
		oncreated
	}: {
		open: boolean;
		onclose: () => void;
		oncreated: (room: Room) => void;
	} = $props();

	let name = $state('');
	let error = $state('');

	const close = () => {
		if (roomStore.creating) {
			return;
		}

		name = '';
		error = '';

		onclose();
	};

	const submit = async () => {
		const trimmedName = name.trim();

		if (trimmedName.length < 3) {
			error = 'Group name must be at least 3 characters';

			return;
		}

		error = '';

		try {
			const room = await roomStore.create(trimmedName);

			name = '';

			oncreated(room);

			onclose();
		} catch (err) {
			error = err instanceof Error ? err.message : 'Failed to create group';
		}
	};
</script>

{#if open}
	<div class="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4">
		<div class="w-full max-w-md rounded-2xl bg-white p-6 shadow-xl">
			<div class="mb-5 flex items-start justify-between">
				<div>
					<h2 class="text-lg font-semibold">Create Group</h2>

					<p class="mt-1 text-sm text-gray-500">Create a new room for your team.</p>
				</div>

				<button
					type="button"
					class="rounded-lg px-2 py-1 text-gray-500 hover:bg-gray-100"
					onclick={close}
					disabled={roomStore.creating}
				>
					✕
				</button>
			</div>

			<form
				onsubmit={(event) => {
					event.preventDefault();

					void submit();
				}}
			>
				<label for="room-name" class="mb-2 block text-sm font-medium"> Group name </label>

				<input
					id="room-name"
					type="text"
					bind:value={name}
					placeholder="Backend Team"
					maxlength="100"
					class="w-full rounded-xl border border-gray-300 px-3 py-2 outline-none focus:border-black"
				/>

				{#if error}
					<p class="mt-2 text-sm text-red-600">
						{error}
					</p>
				{/if}

				<div class="mt-6 flex justify-end gap-2">
					<button
						type="button"
						class="rounded-xl border border-gray-300 px-4 py-2 text-sm hover:bg-gray-50"
						onclick={close}
						disabled={roomStore.creating}
					>
						Cancel
					</button>

					<button
						type="submit"
						class="rounded-xl bg-black px-4 py-2 text-sm text-white disabled:opacity-50"
						disabled={roomStore.creating || !name.trim()}
					>
						{roomStore.creating ? 'Creating...' : 'Create'}
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}
