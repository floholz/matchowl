<!-- The selected matchday's matches on a head-to-head pool page, drawn
     like every other match list: one MatchGroup card of MatchRows. The
     capsules carry this pool's picks (my Save Call, my ban, what the rival
     has revealed); the tip drawer holds the tip and the pick buttons; the
     points column shows my duel points (Save Call and ban applied). The
     round's match ids, picks and points come from the h2h picks payload;
     the match records, teams and my tips are read here. -->
<script lang="ts">
	import type { H2HPicks, H2HPickMark } from '$lib/api';
	import { pb } from '$lib/pb';
	import { auth } from '$lib/auth.svelte';
	import { teamLogoUrl, type Match, type Team, type Tip } from '$lib/tips.svelte';
	import { serverClock } from '$lib/serverclock.svelte';
	import MatchGroup from './MatchGroup.svelte';
	import MatchRow from './MatchRow.svelte';
	import { onDestroy } from 'svelte';

	let {
		picks,
		name,
		sub = '',
		logo = '',
		href = '',
		onChanged = undefined
	}: {
		picks: H2HPicks;
		name: string;
		/** The header's second line (state of the round, what is left). */
		sub?: string;
		logo?: string;
		/** The competition hub's list for this matchday. */
		href?: string;
		/** A tip was saved or a match finished: the parent re-reads picks. */
		onChanged?: () => void;
	} = $props();

	let matches = $state<Match[]>([]);
	let teams = $state<Record<string, Team>>({});
	let tips = $state<Record<string, Tip>>({});
	let openId = $state('');
	let error = $state('');

	const anyOf = (field: string, ids: string[]) => ids.map((id) => `${field} = "${id}"`).join(' || ');
	let ids = $derived(picks.matches.map((m) => m.id));
	let idKey = $derived(ids.join(','));

	$effect(() => {
		const want = idKey;
		if (!want) {
			matches = [];
			return;
		}
		const list = want.split(',');
		error = '';
		Promise.all([
			pb.collection('matches').getFullList({ filter: anyOf('id', list), sort: 'kickoff' }),
			pb.collection('tips').getFullList({ filter: `user = "${auth.user?.id}" && (${anyOf('match', list)})` })
		])
			.then(async ([ms, ts]) => {
				if (want !== idKey) return;
				const teamIds = [...new Set(ms.flatMap((m) => [m.homeTeam, m.awayTeam]).filter((t) => t && !teams[t]))];
				if (teamIds.length) {
					const rows = await pb.collection('teams').getFullList({ filter: anyOf('id', teamIds), expand: 'identity' });
					const next = { ...teams };
					for (const t of rows)
						next[t.id] = {
							id: t.id,
							name: t.name,
							iso2: t.iso2,
							fifaCode: t.fifaCode,
							logo: teamLogoUrl(t.id, t.logo),
							key: (t.expand?.identity?.key as string | undefined) ?? ''
						};
					teams = next;
				}
				const tm: Record<string, Tip> = {};
				for (const r of ts) tm[r.match] = toTip(r);
				tips = tm;
				matches = ms as unknown as Match[];
			})
			.catch(() => (error = 'Could not load the matches.'));
	});

	// Scores move while the matchday is played: follow the results sync.
	// A match that finalizes changes the duel points, so the parent re-reads.
	let unsub: (() => void) | null = null;
	pb.collection('matches')
		.subscribe('*', (e) => {
			const i = matches.findIndex((m) => m.id === e.record.id);
			if (i < 0) return;
			const finalized = !matches[i].finalizedAt && !!e.record.finalizedAt;
			matches[i] = e.record as unknown as Match;
			if (finalized) onChanged?.();
		})
		.then((u) => (unsub = u))
		.catch(() => {});
	onDestroy(() => unsub?.());

	function toTip(r: Record<string, any>): Tip {
		return {
			id: r.id,
			match: r.match,
			ftHome: r.ftHome,
			ftAway: r.ftAway,
			etHome: r.etHome,
			etAway: r.etAway,
			penWinner: r.penWinner,
			advancer: r.advancer
		};
	}

	async function save(m: Match, t: Omit<Tip, 'id' | 'match'>) {
		const data = { user: auth.user?.id, match: m.id, ...t, penWinner: t.penWinner || null };
		const id = tips[m.id]?.id;
		const rec = id ? await pb.collection('tips').update(id, data) : await pb.collection('tips').create(data);
		tips[m.id] = toTip(rec);
		onChanged?.();
	}

	let byId = $derived(Object.fromEntries(picks.matches.map((p) => [p.id, p])));
	const markOf = (id: string): H2HPickMark | null => {
		const p = byId[id];
		if (!p || !(p.saved || p.banned || p.rivalSaved || p.rivalBanned)) return null;
		return { saved: p.saved, banned: p.banned, rivalSaved: p.rivalSaved, rivalBanned: p.rivalBanned };
	};
	/** The status column's second line: the day, when it isn't today. */
	function dayOf(m: Match): string {
		if (m.status === 'finished' || m.status === 'live' || m.finalizedAt) return '';
		const d = new Date(m.kickoff);
		const today = new Date(serverClock.now());
		if (d.toDateString() === today.toDateString()) return '';
		return `${d.toLocaleDateString(undefined, { weekday: 'short' })} ${d.getDate()}`;
	}
</script>

<MatchGroup {name} round={sub} {logo} {href}>
	{#if error}
		<p class="error pad">{error}</p>
	{:else if !matches.length}
		<p class="muted pad">Loading…</p>
	{:else}
		{#each matches as m (m.id)}
			<MatchRow
				match={m}
				team={(id) => teams[id]}
				tip={tips[m.id] ?? null}
				knockout={byId[m.id]?.knockout ?? false}
				points={byId[m.id]?.points}
				marks={markOf(m.id)}
				leg={null}
				onSave={(t) => save(m, t)}
				open={openId === m.id}
				onToggle={() => (openId = openId === m.id ? '' : m.id)}
				href={`/m/${m.id}`}
				sub={dayOf(m)}
			/>
		{/each}
	{/if}
</MatchGroup>

<style>
	.pad {
		margin: 0;
		padding: 0.8rem 1rem;
		font-size: 0.85rem;
	}
</style>
