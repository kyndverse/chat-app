<script lang="ts">
	import { chatStore } from '$lib/stores/chat.svelte';
	import Icon from '$lib/components/common/Icon.svelte';

	let content = $state('');
	let textareaEl: HTMLTextAreaElement | null = null;
	let showEmojiPicker = $state(false);

	const quickEmojis = ['👍', '❤️', '😂', '🔥', '🎉', '🚀', '👏', '✨', '💡', '💯', '👋', '🙏'];

	const addEmoji = (emoji: string) => {
		content += emoji;
		if (textareaEl) {
			textareaEl.focus();
		}
		chatStore.handleTyping(content);
	};

	const adjustTextareaHeight = () => {
		if (!textareaEl) return;
		textareaEl.style.height = 'auto';
		const newHeight = Math.min(textareaEl.scrollHeight, 120);
		textareaEl.style.height = `${newHeight}px`;
	};

	const handleInput = () => {
		adjustTextareaHeight();
		chatStore.handleTyping(content);
	};

	const send = () => {
		const clean = content.trim();
		if (!clean) return;

		const sent = chatStore.sendMessage(clean);
		if (sent) {
			content = '';
			showEmojiPicker = false;
			if (textareaEl) {
				textareaEl.style.height = 'auto';
			}
		}
	};

	const handleKeyDown = (e: KeyboardEvent) => {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			send();
		}
	};
</script>

<div class="shrink-0 border-t border-slate-200/80 bg-white">
	<!-- Typing Indicator Area -->
	<div class="h-6 px-5 pt-1.5">
		{#if chatStore.typingUsers.length > 0}
			<div class="flex items-center gap-2 text-xs text-indigo-600">
				<div class="flex items-center gap-0.5">
					<span class="animate-typing-dot-1 h-1.5 w-1.5 rounded-full bg-indigo-500"></span>
					<span class="animate-typing-dot-2 h-1.5 w-1.5 rounded-full bg-indigo-500"></span>
					<span class="animate-typing-dot-3 h-1.5 w-1.5 rounded-full bg-indigo-500"></span>
				</div>
				<span class="font-medium">
					{chatStore.typingUsers.join(', ')}
					{chatStore.typingUsers.length === 1 ? 'is' : 'are'} typing...
				</span>
			</div>
		{/if}
	</div>

	<!-- Quick Emoji Drawer -->
	{#if showEmojiPicker}
		<div
			class="flex items-center gap-1.5 overflow-x-auto border-t border-slate-100 bg-slate-50/70 px-4 py-2"
		>
			<span class="mr-1 shrink-0 text-xs font-semibold text-slate-400">Quick emojis:</span>
			{#each quickEmojis as emoji}
				<button
					type="button"
					class="flex h-7 w-7 items-center justify-center rounded-lg text-base transition hover:bg-white hover:shadow-xs active:scale-95"
					onclick={() => addEmoji(emoji)}
				>
					{emoji}
				</button>
			{/each}
		</div>
	{/if}

	<!-- Message Form -->
	<form
		class="flex items-end gap-2 p-3 pt-1 sm:p-4"
		onsubmit={(e) => {
			e.preventDefault();
			send();
		}}
	>
		<!-- Emoji Toggle Button -->
		<button
			type="button"
			aria-label="Toggle emoji picker"
			class={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl border transition ${
				showEmojiPicker
					? 'border-indigo-300 bg-indigo-50 text-indigo-600'
					: 'border-slate-200 text-slate-500 hover:bg-slate-100 hover:text-slate-800'
			}`}
			onclick={() => (showEmojiPicker = !showEmojiPicker)}
			title="Add Emoji"
		>
			<Icon name="smile" size={19} />
		</button>

		<!-- Multi-line Text Input -->
		<div class="relative flex-1">
			<textarea
				bind:this={textareaEl}
				bind:value={content}
				oninput={handleInput}
				onkeydown={handleKeyDown}
				rows={1}
				placeholder="Type a message... (Enter to send, Shift+Enter for new line)"
				class="max-h-32 w-full resize-none rounded-xl border border-slate-300 bg-slate-50/50 px-3.5 py-2.5 text-sm leading-relaxed text-slate-900 transition placeholder:text-slate-400 focus:border-indigo-500 focus:bg-white focus:ring-2 focus:ring-indigo-500/20 focus:outline-none"
				maxlength="5000"></textarea>

			{#if content.length > 4000}
				<span
					class={`absolute right-2 bottom-2 font-mono text-[10px] ${
						content.length > 4800 ? 'font-bold text-red-500' : 'text-slate-400'
					}`}
				>
					{content.length}/5000
				</span>
			{/if}
		</div>

		<!-- Send Button -->
		<button
			type="submit"
			aria-label="Send message"
			class="flex h-10 w-10 shrink-0 items-center justify-center rounded-xl bg-indigo-600 text-white shadow-md shadow-indigo-600/20 transition hover:bg-indigo-500 active:scale-95 disabled:cursor-not-allowed disabled:bg-slate-200 disabled:text-slate-400 disabled:shadow-none"
			disabled={!content.trim()}
			title="Send message"
		>
			<Icon name="send" size={17} />
		</button>
	</form>
</div>
