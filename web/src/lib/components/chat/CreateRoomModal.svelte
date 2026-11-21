<script lang="ts">
	import { roomStore } from '$lib/stores/room.svelte';
	import type { Room } from '$lib/types/room';
	import Icon from '$lib/components/common/Icon.svelte';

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
		if (roomStore.creating) return;
		name = '';
		error = '';
		onclose();
	};

	const submit = async () => {
		const trimmedName = name.trim();
		if (trimmedName.length < 3) {
			error = 'Group name must be at least 3 characters.';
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
	<div
		class="fixed inset-0 z-50 flex items-center justify-center bg-slate-900/50 p-4 backdrop-blur-xs transition-opacity"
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
			class="w-full max-w-md overflow-hidden rounded-3xl border border-slate-200/80 bg-white p-6 shadow-2xl"
		>
			<!-- Header -->
			<div class="mb-5 flex items-start justify-between">
				<div class="flex items-center gap-3">
					<div
						class="flex h-10 w-10 items-center justify-center rounded-xl bg-indigo-50 text-indigo-600"
					>
						<Icon name="users" size={20} />
					</div>
					<div>
						<h2 class="text-base font-bold text-slate-900">Create New Group</h2>
						<p class="text-xs text-slate-500">Create a collaborative channel for your team.</p>
					</div>
				</div>

				<button
					type="button"
					aria-label="Close dialog"
					class="flex h-8 w-8 items-center justify-center rounded-lg text-slate-400 transition hover:bg-slate-100 hover:text-slate-700"
					onclick={close}
					disabled={roomStore.creating}
				>
					<Icon name="close" size={16} />
				</button>
			</div>

			<form
				onsubmit={(event) => {
					event.preventDefault();
					void submit();
				}}
				class="space-y-4"
			>
				<div>
					<label
						for="new-room-name"
						class="mb-1.5 block text-xs font-semibold tracking-wider text-slate-600 uppercase"
					>
						Group Name
					</label>
					<input
						id="new-room-name"
						type="text"
						bind:value={name}
						placeholder="e.g. Design Team, Project Alpha"
						maxlength="100"
						class="w-full rounded-xl border border-slate-300 bg-slate-50/50 px-3.5 py-2.5 text-sm text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:ring-2 focus:ring-indigo-500/20 focus:outline-none"
						disabled={roomStore.creating}
					/>
					<p class="mt-1 text-[11px] text-slate-400">Must be at least 3 characters.</p>
				</div>

				{#if error}
					<div
						class="flex items-start gap-2 rounded-xl border border-red-200 bg-red-50 p-3 text-xs text-red-700"
					>
						<Icon name="info" size={15} class="shrink-0 text-red-500" />
						<span>{error}</span>
					</div>
				{/if}

				<div class="mt-6 flex justify-end gap-2.5 pt-2">
					<button
						type="button"
						class="rounded-xl border border-slate-200 px-4 py-2.5 text-xs font-semibold text-slate-600 transition hover:bg-slate-50"
						onclick={close}
						disabled={roomStore.creating}
					>
						Cancel
					</button>

					<button
						type="submit"
						class="flex items-center gap-1.5 rounded-xl bg-indigo-600 px-5 py-2.5 text-xs font-semibold text-white shadow-md shadow-indigo-600/20 transition hover:bg-indigo-500 active:scale-95 disabled:opacity-50"
						disabled={roomStore.creating || name.trim().length < 3}
					>
						{#if roomStore.creating}
							<span
								class="h-3.5 w-3.5 animate-spin rounded-full border-2 border-white border-t-transparent"
							></span>
							<span>Creating...</span>
						{:else}
							<Icon name="plus" size={14} />
							<span>Create Channel</span>
						{/if}
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}
