(() => {
  const reduceMotion = window.matchMedia("(prefers-reduced-motion: reduce)").matches;
  const statusEl = document.getElementById("copy-status");

  /* ---------- Terminal: reveal the real log line by line ---------- */
  const terminal = document.querySelector("[data-terminal]");
  if (terminal && !reduceMotion) {
    const lines = Array.from(terminal.querySelectorAll(".tl"));
    let started = false;
    const run = () => {
      if (started) return;
      started = true;
      terminal.classList.add("is-armed");
      lines.forEach((line, i) => {
        window.setTimeout(() => line.classList.add("is-on"), 140 + i * 170);
      });
      window.setTimeout(() => terminal.classList.remove("is-armed"), 140 + lines.length * 170 + 400);
    };
    if ("IntersectionObserver" in window) {
      const io = new IntersectionObserver(
        (entries) => {
          entries.forEach((entry) => {
            if (entry.isIntersecting) {
              run();
              io.disconnect();
            }
          });
        },
        { threshold: 0.25 }
      );
      io.observe(terminal);
    } else {
      run();
    }
  }

  /* ---------- Section reveals (opacity + transform only) ---------- */
  const revealEls = Array.from(document.querySelectorAll("[data-reveal]"));
  if (revealEls.length) {
    if (reduceMotion || !("IntersectionObserver" in window)) {
      revealEls.forEach((el) => el.classList.add("is-in"));
    } else {
      document.documentElement.classList.add("js");
      const io = new IntersectionObserver(
        (entries) => {
          entries.forEach((entry) => {
            if (entry.isIntersecting) {
              entry.target.classList.add("is-in");
              io.unobserve(entry.target);
            }
          });
        },
        { threshold: 0.12 }
      );
      revealEls.forEach((el) => io.observe(el));
      /* Safety net: never leave content hidden if observation stalls */
      window.setTimeout(() => revealEls.forEach((el) => el.classList.add("is-in")), 2500);
    }
  }

  /* ---------- Quick start tabs ---------- */
  document.querySelectorAll("[data-tabs]").forEach((root) => {
    const tabs = Array.from(root.querySelectorAll('[role="tab"]'));
    const panels = tabs.map((tab) => document.getElementById(tab.getAttribute("aria-controls")));

    const activate = (index, focus = false) => {
      tabs.forEach((tab, i) => {
        const selected = i === index;
        tab.setAttribute("aria-selected", selected ? "true" : "false");
        tab.tabIndex = selected ? 0 : -1;
        if (panels[i]) panels[i].hidden = !selected;
      });
      if (focus) tabs[index].focus();
    };

    tabs.forEach((tab, i) => {
      tab.addEventListener("click", () => activate(i));
      tab.addEventListener("keydown", (event) => {
        let next = null;
        if (event.key === "ArrowRight") next = (i + 1) % tabs.length;
        else if (event.key === "ArrowLeft") next = (i - 1 + tabs.length) % tabs.length;
        else if (event.key === "Home") next = 0;
        else if (event.key === "End") next = tabs.length - 1;
        if (next !== null) {
          event.preventDefault();
          activate(next, true);
        }
      });
    });

    /* Without JS every panel renders in order; with JS show only the selected one */
    const initial = Math.max(0, tabs.findIndex((tab) => tab.getAttribute("aria-selected") === "true"));
    activate(initial);
  });

  /* ---------- Copy buttons ---------- */
  const writeClipboard = async (text) => {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text);
      return;
    }
    const area = document.createElement("textarea");
    area.value = text;
    area.setAttribute("readonly", "");
    area.style.position = "fixed";
    area.style.opacity = "0";
    document.body.appendChild(area);
    area.select();
    let ok = false;
    try {
      ok = document.execCommand("copy");
    } finally {
      document.body.removeChild(area);
    }
    if (!ok) throw new Error("copy failed");
  };

  document.querySelectorAll("[data-copy], [data-copy-target]").forEach((btn) => {
    const original = btn.textContent.trim();
    let timer = null;
    btn.addEventListener("click", async () => {
      let text = btn.getAttribute("data-copy");
      if (!text) {
        const source = document.getElementById(btn.getAttribute("data-copy-target"));
        text = source ? source.textContent : "";
      }
      if (!text) return;
      try {
        await writeClipboard(text);
        btn.textContent = btn.classList.contains("copy-btn") ? "已复制" : "已复制安装命令";
        if (statusEl) statusEl.textContent = "命令已复制到剪贴板";
      } catch (err) {
        btn.textContent = "复制失败，请手动选择";
        if (statusEl) statusEl.textContent = "复制失败，请手动选择命令文本";
      }
      window.clearTimeout(timer);
      timer = window.setTimeout(() => {
        btn.textContent = original;
      }, 1800);
    });
  });
})();
