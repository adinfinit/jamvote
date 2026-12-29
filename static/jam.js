(function(global) {
	"use strict";

	var adjective = ["adamant", "adroit", "amatory", "animistic", "antic", "arcadian", "baleful", "bellicose", "bilious", "boorish", "calamitous", "caustic", "cerulean", "comely", "concomitant", "contumacious", "corpulent", "crapulous", "defamatory", "didactic", "dilatory", "dowdy", "efficacious", "effulgent", "egregious", "endemic", "equanimous", "execrable", "fastidious", "feckless", "fecund", "friable", "fulsome", "garrulous", "guileless", "gustatory", "heuristic", "histrionic", "hubristic", "incendiary", "insidious", "insolent", "intransigent", "inveterate", "invidious", "irksome", "jejune", "jocular", "judicious", "lachrymose", "limpid", "loquacious", "luminous", "mannered", "mendacious", "meretricious", "minatory", "mordant", "munificent", "nefarious", "noxious", "obtuse", "parsimonious", "pendulous", "pernicious", "pervasive", "petulant", "platitudinous", "precipitate", "propitious", "puckish", "querulous", "quiescent", "rebarbative", "recalcitant", "redolent", "rhadamanthine", "risible", "ruminative", "sagacious", "salubrious", "sartorial", "sclerotic", "serpentine", "spasmodic", "strident", "taciturn", "tenacious", "tremulous", "trenchant", "turbulent", "turgid", "ubiquitous", "uxorious", "verdant", "voluble", "voracious", "wheedling", "withering", "zealous", "floofy"];
	var noun = ["ninja", "chair", "pancake", "statue", "unicorn", "rainbows", "laser", "senor", "bunny", "captain", "nibblets", "cupcake", "carrot", "gnomes", "glitter", "potato", "salad", "toejam", "curtains", "beets", "toilet", "exorcism", "stick figures", "mermaid eggs", "sea barnacles", "dragons", "jellybeans", "snakes", "dolls", "bushes", "cookies", "apples", "ice cream", "ukulele", "kazoo", "banjo", "opera singer", "circus", "trampoline", "carousel", "carnival", "locomotive", "hot air balloon", "praying mantis", "animator", "artisan", "artist", "colorist", "inker", "coppersmith", "director", "designer", "flatter", "stylist", "leadman", "limner", "make-up artist", "model", "musician", "penciller", "producer", "scenographer", "set decorator", "silversmith", "teacher", "auto mechanic", "beader", "bobbin boy", "clerk of the chapel", "filling station attendant", "foreman", "maintenance engineering", "mechanic", "miller", "moldmaker", "panel beater", "patternmaker", "plant operator", "plumber", "sawfiler", "shop foreman", "soaper", "stationary engineer", "wheelwright", "woodworkers", "beavers", "cats", "floofs"];
	var verb = ['destroy', 'can’t even', 'win', 'have guns', 'get jokes', 'know things', 'trivialize', 'lift', 'guess well', 'lawyer up', 'care'];

	global.GenerateTeamName = function() {
		return TitleCase(pick(teamFormats)());
	};

	var teamFormats = [
		function() {
			return pick(adjective) + " " + pick(noun);
		},
		function() {
			return pick(adjective) + " " + pick(adjective);
		},
		function() {
			return "The " + pick(adjective);
		},
		function() {
			return "Team " + pick(adjective);
		},
		function() {
			return "Team " + pick(noun);
		},
		function() {
			return pick(noun) + " " + pick(verb);
		},
		function() {
			return pick(noun) + " don't " + pick(verb);
		},
		function() {
			return pick(noun) + " with " + pick(noun);
		},
		function() {
			return pick(verb) + " & " + pick(verb);
		},
		function() {
			return pick(verb) + " " + pick(noun);
		}
	];

	global.GenerateGameName = function() {
		return TitleCase(pick(gameFormats)());
	};

	var gameFormats = [
		function() {
			return pick(adjective) + " " + pick(noun);
		},
		function() {
			return pick(adjective) + " " + pick(adjective);
		},
		function() {
			return "The " + pick(adjective);
		},
		function() {
			return "Fall of " + pick(noun);
		},
		function() {
			return "Tragedy of " + pick(noun);
		},
		function() {
			return pick(noun) + " " + pick(verb);
		},
		function() {
			return pick(noun) + " with " + pick(noun);
		},
		function() {
			return pick(verb) + " & " + pick(verb);
		},
		function() {
			return pick(verb) + " " + pick(noun) + " with " + pick(noun);
		}
	];

	function pick(list) {
		return list[Math.floor(Math.random() * list.length)];
	}

	function TitleCase(str) {
		return str.replace(/\w\S*/g, function(txt) {
			return txt.charAt(0).toUpperCase() + txt.substr(1).toLowerCase();
		}).replace(/\bOr\b/g, "or");
	}

	global.StartCountdown = function(id, time) {
		var element = document.getElementById(id);

		var hoursel = element.getElementsByClassName("timer-hours")[0];
		var minutesel = element.getElementsByClassName("timer-minutes")[0];
		var secondsel = element.getElementsByClassName("timer-seconds")[0];

		var endtime = new Date(time);

		function pad(x) {
			return x < 0 ? x : x < 10 ? "0" + x : x;
		}

		function update() {
			var now = new Date();
			var totalSeconds = (endtime - now) / 1000;
			if (totalSeconds < 0) {
				if (element.classList) {
					element.classList.add("timer-expired");
					totalSeconds = -totalSeconds;
				}
			}

			var hours = (totalSeconds / (60 * 60)) | 0;
			var minutes = ((totalSeconds / 60) - hours * 60) | 0;
			var seconds = (totalSeconds - minutes * 60 - hours * 60 * 60) | 0;

			hoursel.innerText = pad(hours);
			minutesel.innerText = pad(minutes);
			secondsel.innerText = pad(seconds);
		}
		update();

		window.setInterval(update, 1000);
	};
})(window);

// Sort each results table independently, keeping the original rank with its row.
document.addEventListener("DOMContentLoaded", function() {
	"use strict";
	if (!Element.prototype.replaceChildren) return;

	document.querySelectorAll("table.results-table").forEach(function(table) {
		const body = table.tBodies[0];
		const rows = Array.from(body.rows);
		if (!rows.length) return;

		const collator = new Intl.Collator(undefined, {numeric: true, sensitivity: "base"});
		let active = table.tHead.querySelector("th[aria-sort]");

		function sortBy(column) {
			const ascending = column.getAttribute("aria-sort") === "descending";
			active.removeAttribute("aria-sort");
			active = column;
			column.setAttribute("aria-sort", ascending ? "ascending" : "descending");

			// Always start from the server order so ties ignore earlier sorts.
			const text = column.dataset.sort === "text";
			const entries = rows.map(function(row) {
				const cell = row.cells[column.cellIndex];
				const label = cell && cell.colSpan === 1 ? cell.textContent.trim() : "";
				const value = text ? label : Number(label);
				const noncompeting = column.dataset.sort === "score" && row.hasAttribute("data-noncompeting");
				return {row, value, noncompeting, missing: label === "" || Number.isNaN(value)};
			});
			entries.sort(function(a, b) {
				// Noncompeting teams can receive votes but are outside the rankings.
				if (a.noncompeting !== b.noncompeting) return a.noncompeting ? 1 : -1;
				// Missing values stay last in either direction.
				if (a.missing || b.missing) return Number(a.missing) - Number(b.missing);
				const order = text ? collator.compare(a.value, b.value) : a.value - b.value;
				return ascending ? order : -order;
			});
			entries.forEach(function({row}, index) {
				const current = body.rows[index];
				if (row === current) return;
				if (body.moveBefore) body.moveBefore(row, current);
				else body.insertBefore(row, current);
			});
		}

		table.tHead.querySelectorAll("th").forEach(function(column) {
			const button = document.createElement("button");
			button.type = "button";
			button.textContent = column.textContent;
			button.setAttribute("aria-label", column.title || column.textContent);
			button.addEventListener("click", () => sortBy(column));
			column.replaceChildren(button);
		});
	});
});

// Theme Toggle - Dark/Light Mode
(function() {
	var STORAGE_KEY = 'jamvote-theme';

	function getPreferred() {
		var saved = localStorage.getItem(STORAGE_KEY);
		if (saved) return saved;
		return window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light';
	}

	function applyTheme(theme) {
		if (theme === 'dark') {
			document.documentElement.setAttribute('data-theme', 'dark');
		} else {
			document.documentElement.removeAttribute('data-theme');
		}
		updateToggleIcon(theme);
	}

	function updateToggleIcon(theme) {
		var btn = document.getElementById('theme-toggle');
		if (!btn) return;
		btn.textContent = theme === 'dark' ? '\u2600' : '\u263E';
		btn.setAttribute('aria-label', theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode');
		btn.setAttribute('title', theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode');
	}

	function toggle() {
		var current = document.documentElement.getAttribute('data-theme') === 'dark' ? 'dark' : 'light';
		var next = current === 'dark' ? 'light' : 'dark';
		localStorage.setItem(STORAGE_KEY, next);
		applyTheme(next);
	}

	// Apply saved theme immediately to prevent flash
	applyTheme(getPreferred());

	// Listen for system theme changes
	window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', function(e) {
		if (!localStorage.getItem(STORAGE_KEY)) {
			applyTheme(e.matches ? 'dark' : 'light');
		}
	});

	// Wire up button and mobile nav once DOM is ready
	document.addEventListener('DOMContentLoaded', function() {
		var btn = document.getElementById('theme-toggle');
		if (btn) {
			btn.addEventListener('click', toggle);
			updateToggleIcon(getPreferred());
		}

	});
})();