(() => {
  const token = document.querySelector('meta[name="elish-token"]')?.content || "";
  const state = {
    pkg: null,
    device: null,
    activeTab: "full",
    selectedBoot: "",
    customBoot: null,
    wipeData: true,
    dryRun: false,
    running: false,
    verifiedAllOK: false,
    selectedModules: new Set(),
    verifyMap: {},
    verifyFilter: "all",
    logs: [],
  };

  const $ = (id) => document.getElementById(id);

  async function api(path, body) {
    const opts = {
      method: body === undefined ? "GET" : "POST",
      headers: { "X-Elish-Token": token },
    };
    if (body !== undefined) {
      opts.headers["Content-Type"] = "application/json";
      opts.body = JSON.stringify(body);
    }
    const resp = await fetch(path, opts);
    return resp.json();
  }

  function showToast(msg) {
    const el = $("toast");
    el.textContent = msg;
    el.classList.remove("hidden");
    clearTimeout(showToast._t);
    showToast._t = setTimeout(() => el.classList.add("hidden"), 3000);
  }

  function fmtSize(bytes) {
    if (!bytes) return "0 B";
    if (bytes >= 1073741824) return (bytes / 1073741824).toFixed(2) + " GB";
    if (bytes >= 1048576) return (bytes / 1048576).toFixed(1) + " MB";
    if (bytes >= 1024) return (bytes / 1024).toFixed(1) + " KB";
    return bytes + " B";
  }

  function esc(s) {
    return String(s ?? "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  // ---------- Console Drawer ----------
  function setDrawerOpen(open) {
    const d = $("console-drawer");
    d.classList.toggle("collapsed", !open);
    $("btn-toggle-drawer").textContent = open ? "收起日志 ▼" : "展开日志 ▲";
  }

  function appendConsoleLine(level, time, msg) {
    const lineText = `[${time}] [${level}] ${msg}`;
    state.logs.push(lineText);
    const out = $("console-output");
    const div = document.createElement("div");
    div.className = "log-line log-" + (level || "INFO");
    div.textContent = lineText;
    out.appendChild(div);
    out.scrollTop = out.scrollHeight;
  }

  function setProgress(pct, detail) {
    const clamped = Math.max(0, Math.min(100, pct || 0));
    const pctEl = $("pipeline-pct");
    const pBar = $("pipeline-bar");
    const dBar = $("drawer-progress-fill");
    pctEl.textContent = clamped + "%";
    pBar.style.width = clamped + "%";
    $("drawer-pct").textContent = clamped + "%";
    dBar.style.width = clamped + "%";

    const isDone = clamped === 100;
    const isActive = clamped > 0 && clamped < 100;
    pctEl.classList.toggle("active", isActive);
    pctEl.classList.toggle("done", isDone);
    pBar.classList.toggle("done", isDone);
    dBar.classList.toggle("done", isDone);

    if (detail) {
      $("pipeline-status-text").textContent = detail;
      $("console-status").textContent = detail;
    }
  }

  function updateModuleInstallBtn() {
    const btn = $("btn-install-modules");
    if (!btn) return;
    const count = state.selectedModules.size;
    btn.textContent = count > 0 ? `安装所选模块 (${count})` : "安装所选模块";
    btn.disabled = state.running || count === 0;
  }

  function resetStepper() {
    document.querySelectorAll("#full-stepper li").forEach((li) => {
      li.classList.remove("running", "done", "error", "skipped");
    });
  }

  function setRunningUI(running, taskName) {
    state.running = running;
    const ind = $("console-indicator");
    ind.classList.toggle("running", running);
    if (running) ind.classList.remove("error");
    $("btn-stop-task").classList.toggle("hidden", !running);
    const actionIds = [
      "btn-start-full-flash",
      "btn-flash-single-boot",
      "btn-disable-avb",
      "btn-slot-a",
      "btn-slot-b",
      "btn-install-ksu",
      "btn-install-modules",
      "btn-verify-all",
      "btn-export-diag",
      "btn-pick-pkg",
    ];
    actionIds.forEach((id) => {
      const el = $(id);
      if (el) el.disabled = running;
    });
    updateModuleInstallBtn();
    if (running && taskName) {
      $("console-status").textContent = "执行中：" + taskName;
      setDrawerOpen(true);
    }
  }

  // ---------- Anchored Tab 1 CTA Summary ----------
  function updateTab1CTABar() {
    const bar = $("tab1-cta-bar");
    bar.classList.toggle("hidden", state.activeTab !== "full");
    const chosen = (state.pkg?.bootOptions || []).find((b) => b.filename === state.selectedBoot);
    if (chosen) {
      $("cta-summary-main").textContent = `已选启动镜像：${chosen.title} (${chosen.filename})`;
    } else {
      $("cta-summary-main").textContent = "请先选择启动镜像";
    }
    const wipeLabel = state.wipeData ? "双清重刷" : "保留数据";
    const fwLabel = $("chk-skip-fw")?.checked ? "跳过固件" : "含 18 枚固件";
    const rebootLabel = $("chk-auto-reboot")?.checked ? "刷完自动重启" : "停留在 Fastboot";
    const dryLabel = state.dryRun ? " · 模拟演练" : "";
    $("cta-summary-sub").textContent = `${wipeLabel} · ${fwLabel} · ${rebootLabel}${dryLabel}`;
    $("btn-start-full-flash").textContent = state.dryRun ? "模拟刷机 (DryRun)" : "开始刷机";
    $("topbar-dryrun-pill").classList.toggle("hidden", !state.dryRun);
  }

  // ---------- Render Package ----------
  function updateTopPkgStatus() {
    const el = $("strip-pkg-text");
    const pkg = state.pkg;
    if (!pkg || !pkg.found) {
      el.className = "strip-pkg";
      el.textContent = "未加载线刷包";
      return;
    }
    if (pkg.missingCount > 0) {
      el.className = "strip-pkg err";
      el.textContent = `缺失 ${pkg.missingCount}/${pkg.imageCount} 枚镜像`;
    } else if (state.verifiedAllOK) {
      el.className = "strip-pkg ok";
      el.textContent = `${pkg.imageCount} 镜像已校验`;
    } else {
      el.className = "strip-pkg";
      el.textContent = `${pkg.imageCount} 镜像已就绪`;
    }
  }

  function renderPackage(pkg) {
    state.pkg = pkg;
    state.verifiedAllOK = false;
    updateTopPkgStatus();

    const hint = $("sidebar-pkg-hint");
    if (!pkg || !pkg.found) {
      hint.textContent = "未找到线刷包，请手动选择目录";
      hint.title = "";
      $("full-boot-grid").innerHTML = `<div class="empty-hint">未检测到 <code>资料与清单\\image_hashes.json</code>，请点击左下角「选择线刷包目录」。</div>`;
      updateTab1CTABar();
      return;
    }

    hint.textContent = pkg.packageName || pkg.rootDir;
    hint.title = pkg.rootDir;
    $("full-pkg-badge").textContent = pkg.packageName || "D09 完整线刷";

    const boots = pkg.bootOptions || [];
    if (!state.selectedBoot || !boots.some((b) => b.filename === state.selectedBoot)) {
      const rec = boots.find((b) => b.recommended) || boots[0];
      state.selectedBoot = rec ? rec.filename : "";
    }
    renderBootGrid();
    renderSingleBootSelector();
    renderKSUManager(pkg.ksuManagerApk);
    renderModules(pkg.modules || []);
    renderVerifyTable();
    updateTab1CTABar();
  }

  function renderBootGrid() {
    const grid = $("full-boot-grid");
    const boots = state.pkg?.bootOptions || [];
    if (!boots.length) {
      grid.innerHTML = `<div class="empty-hint">未在 images\\ 中发现 boot*.img。</div>`;
      return;
    }
    grid.innerHTML = boots
      .map((b) => {
        const sel = b.filename === state.selectedBoot;
        const deepWarn = b.bootInfo?.hasDeepSleep ? "" : `<span class="pill-muted pill-err">缺少 deep</span>`;
        return `
          <div class="boot-card ${sel ? "selected" : ""}" data-boot="${esc(b.filename)}" tabindex="0" role="radio" aria-checked="${sel}">
            <div class="boot-card-top">
              <div class="boot-left">
                <span class="boot-title">${esc(b.title)}</span>
                <span class="pill-muted">${esc(b.badge)}</span>
                ${deepWarn}
              </div>
              <span class="boot-size">${fmtSize(b.size)}</span>
            </div>
            <div class="boot-desc">${esc(b.description)}</div>
          </div>`;
      })
      .join("");

    grid.querySelectorAll(".boot-card").forEach((card) => {
      const selectThis = () => {
        state.selectedBoot = card.dataset.boot;
        renderBootGrid();
        updateTab1CTABar();
      };
      card.addEventListener("click", selectThis);
      card.addEventListener("keydown", (e) => {
        if (e.key === "Enter" || e.key === " ") {
          e.preventDefault();
          selectThis();
        }
      });
    });

    $("selected-boot-meta").textContent = state.selectedBoot
      ? `写入 boot_a · ${state.selectedBoot}`
      : "写入 boot_a";
  }

  function renderSingleBootSelector() {
    const sel = $("single-boot-select");
    const boots = state.pkg?.bootOptions || [];
    sel.innerHTML = boots
      .map((b) => `<option value="${esc(b.path)}">${esc(b.filename)} — ${esc(b.title)}</option>`)
      .join("");
    if (state.customBoot) {
      const opt = document.createElement("option");
      opt.value = state.customBoot.path;
      opt.textContent = `[自定义] ${state.customBoot.filename}`;
      opt.selected = true;
      sel.appendChild(opt);
    }
    updateSingleBootInspect();
  }

  function updateSingleBootInspect() {
    const val = $("single-boot-select").value;
    let bi = null;
    if (state.customBoot && state.customBoot.path === val) {
      bi = state.customBoot;
    } else {
      const found = (state.pkg?.bootOptions || []).find((b) => b.path === val);
      bi = found?.bootInfo || null;
    }
    if (!bi) {
      $("sb-name").textContent = "—";
      $("sb-header").textContent = "—";
      $("sb-deep").textContent = "—";
      return;
    }
    $("sb-name").textContent = `${bi.filename} (${fmtSize(bi.size)})`;
    $("sb-header").textContent = bi.validMagic ? `ANDROID! Header v${bi.headerVersion}` : `无效 (${bi.error})`;
    $("sb-deep").innerHTML = bi.hasDeepSleep
      ? `<span class="txt-ok">mem_sleep_default=deep ✓</span>`
      : `<span class="txt-err">缺少 mem_sleep_default=deep（已拦截）</span>`;
  }

  function renderKSUManager(apk) {
    const badge = $("ksu-apk-badge");
    const name = $("ksu-apk-name");
    const meta = $("ksu-apk-meta");
    const btn = $("btn-install-ksu");
    if (!apk) {
      badge.className = "pill-muted pill-warn";
      badge.textContent = "未找到 APK";
      name.textContent = "未在包内发现 KernelSU Manager APK";
      meta.textContent = "请检查 KernelSU_v3.3.2_附加 文件夹";
      btn.disabled = true;
      return;
    }
    name.textContent = apk.filename;
    meta.textContent = `${fmtSize(apk.size)} · SHA-256 ${apk.sha256.slice(0, 16)}...`;
    if (apk.certResult?.officialKsuOk) {
      badge.className = "pill-muted";
      badge.textContent = `官方签名通过 · ${apk.certResult.certSize} B`;
      btn.disabled = state.running;
    } else {
      badge.className = "pill-muted pill-err";
      badge.textContent = "签名异常（已拦截）";
      btn.disabled = true;
    }
  }

  function renderModules(mods) {
    const box = $("module-list");
    if (!mods.length) {
      box.innerHTML = `<div class="empty-hint">未发现随包附带的 KernelSU 模块 ZIP。</div>`;
      updateModuleInstallBtn();
      return;
    }
    box.innerHTML = mods
      .map((m) => {
        const checked = state.selectedModules.has(m.id);
        const cls = m.deprecated ? "mod-item deprecated" : checked ? "mod-item checked" : "mod-item";
        const badgeCls = m.deprecated ? "pill-muted pill-err" : "pill-muted";
        const metaParts = [m.version, fmtSize(m.size)];
        if (m.id === "pogo_kb_fix") {
          metaParts.push(m.daemonValid ? "2B 补丁已验证" : "补丁哈希异常");
        }
        return `
          <label class="${cls}" data-mod="${esc(m.id)}">
            <input type="checkbox" value="${esc(m.id)}" ${checked ? "checked" : ""} ${m.deprecated ? "disabled" : ""} />
            <div class="mod-body">
              <div class="mod-head">
                <strong>${esc(m.name || m.id)}</strong>
                <span class="${badgeCls}">${esc(m.badge)}</span>
                <span class="mod-meta-inline">${esc(metaParts.filter(Boolean).join(" · "))}</span>
              </div>
              <div class="mod-desc">${esc(m.description || m.filename)}</div>
              ${m.warning ? `<div class="mod-warn">注意：${esc(m.warning)}</div>` : ""}
            </div>
          </label>`;
      })
      .join("");

    box.querySelectorAll('input[type="checkbox"]').forEach((cb) => {
      cb.addEventListener("change", () => {
        if (cb.checked) state.selectedModules.add(cb.value);
        else state.selectedModules.delete(cb.value);
        renderModules(mods);
      });
    });
    updateModuleInstallBtn();
  }

  function renderVerifyTable() {
    const imgs = state.pkg?.images || [];
    $("vf-count-all").textContent = imgs.length;
    const rows = imgs.filter((im) => {
      if (state.verifyFilter === "boot_avb") return im.category === "boot" || im.category === "vbmeta";
      if (state.verifyFilter === "fail") {
        const st = state.verifyMap[im.filename]?.status;
        return !im.exists || (st && st !== "PASS");
      }
      return true;
    });

    $("verify-tbody").innerHTML = rows
      .map((im) => {
        const vr = state.verifyMap[im.filename];
        let stHtml = im.exists ? `<span class="txt-muted">待校验</span>` : `<span class="txt-err">缺失</span>`;
        if (vr) {
          if (vr.status === "PASS") stHtml = `<span class="txt-ok">✓ 通过</span>`;
          else if (vr.status === "WARN") stHtml = `<span class="txt-warn">⚠ 告警</span>`;
          else stHtml = `<span class="txt-err">✕ ${esc(vr.status)}</span>`;
        }
        let extra = `<span class="txt-muted">—</span>`;
        if (im.bootInfo) {
          extra = im.bootInfo.hasDeepSleep
            ? `<span class="txt-muted">Boot v${im.bootInfo.headerVersion} · deep</span>`
            : `<span class="txt-err">缺少 deep</span>`;
        } else if (im.avbInfo) {
          extra = im.avbInfo.disabled
            ? `<span class="txt-muted">AVB0 flags=2</span>`
            : `<span class="txt-err">AVB0 异常</span>`;
        }
        return `
          <tr>
            <td><code>${esc(im.filename)}</code></td>
            <td>${esc(im.partition)}</td>
            <td class="txt-muted">${fmtSize(im.actualSize || im.expectedSize)}</td>
            <td>${extra}</td>
            <td>${stHtml}</td>
          </tr>`;
      })
      .join("");
  }

  // ---------- Unified Top Device Status Strip ----------
  function renderDevice(dev) {
    state.device = dev;
    const dot = $("strip-dot");
    const txt = $("strip-device-text");
    const errBanner = $("device-error-banner");

    if (!dev || !dev.connected) {
      dot.className = "status-dot";
      txt.textContent = "未连接设备（请进入 Fastboot 或开启 USB 调试）";
      errBanner.classList.add("hidden");
      return;
    }

    const parts = [];
    const model = dev.product || "未知机型";
    const isElish = model.toLowerCase() === "elish";

    if (dev.mode === "fastboot") {
      parts.push("Fastboot 已连接", model);
      parts.push(dev.unlocked === "yes" ? "BL 已解锁" : `BL ${dev.unlocked || "未解锁"}`);
      if (dev.currentSlot) parts.push(`槽位 ${dev.currentSlot.toUpperCase()}`);
      dot.className = isElish && dev.unlocked === "yes" ? "status-dot ok" : "status-dot err";
    } else if (dev.mode === "fastbootd") {
      parts.push("Fastbootd 已连接", model, "需重启至 Bootloader");
      dot.className = "status-dot warn";
    } else if (dev.mode === "adb") {
      parts.push("ADB 已连接", model);
      if (dev.currentSlot) parts.push(`槽位 ${dev.currentSlot.toUpperCase()}`);
      if (dev.health?.checked) {
        parts.push(dev.health.rootReady ? "Root 已授权" : "未授权 Shell Root");
      }
      dot.className = isElish ? "status-dot blue" : "status-dot err";
    }

    txt.textContent = parts.join(" · ");

    if (dev.error) {
      errBanner.textContent = "设备提示：" + dev.error;
      errBanner.classList.remove("hidden");
    } else {
      errBanner.classList.add("hidden");
    }

    if (dev.health?.checked) {
      renderHealth(dev.health);
    }
  }

  function renderHealth(h) {
    if (!h || !h.checked) return;
    $("h-memsleep").textContent = h.memSleep || "未知";
    $("h-pmkeep").textContent = h.pmKeepLoaded ? "已加载 ✓" : h.pmKeepDetail || "未加载";
    $("h-pogo-usb").textContent =
      h.pogoUsbControl || h.pogoUsbRuntimeStatus
        ? `${h.pogoUsbControl || "?"} / ${h.pogoUsbRuntimeStatus || "?"}`
        : "未读取";
    $("h-ksu").textContent = h.ksuManagerVersion ? `Manager ${h.ksuManagerVersion}` : "未安装 Manager";
    $("h-ksu-sub").textContent = h.rootReady
      ? `Shell Root 已授权 (${h.ksudVersion || "ksud 就绪"})`
      : "未授予 Shell Root（模块将自动推送至下载目录）";
    $("pogo-usb-conflict-banner").classList.toggle("hidden", !h.deprecatedPogoUsbActive);
  }

  // ---------- SSE Connection ----------
  function connectSSE() {
    const es = new EventSource(`/api/events?token=${encodeURIComponent(token)}`);
    es.onmessage = (e) => {
      try {
        const ev = JSON.parse(e.data);
        if (ev.type === "log") {
          appendConsoleLine(ev.level, ev.time, ev.message);
        } else if (ev.type === "progress") {
          setProgress(ev.percent, ev.message);
        } else if (ev.type === "step") {
          const li = document.querySelector(`#full-stepper li[data-step="${ev.stepId}"]`);
          if (li) {
            li.classList.remove("running", "done", "error", "skipped");
            if (ev.status) li.classList.add(ev.status);
          }
        } else if (ev.type === "verify_item" && ev.data) {
          state.verifyMap[ev.data.filename] = ev.data;
          renderVerifyTable();
        } else if (ev.type === "task_start") {
          setRunningUI(true, ev.task);
          if (ev.task && ev.task.includes("校验")) {
            $("verify-summary-line").textContent = "正在离线校验全部镜像 SHA-256...";
          }
        } else if (ev.type === "task_end") {
          setRunningUI(false);
          const ok = !!ev.success;
          if (!ok) {
            $("pipeline-pct").classList.remove("done", "active");
            $("pipeline-bar").classList.remove("done");
            $("drawer-progress-fill").classList.remove("done");
          }
          $("console-indicator").classList.toggle("error", !ok);
          $("console-status").textContent = ok ? `完成：${ev.task}` : `失败：${ev.message}`;
          showToast(ok ? `${ev.task} 完成` : `${ev.task} 失败：${ev.message}`);

          if (ev.task && ev.task.includes("校验") && ev.data) {
            const { passed = 0, failed = 0, total = 0 } = ev.data;
            if (failed === 0 && total > 0) {
              state.verifiedAllOK = true;
              $("verify-summary-line").innerHTML = `<span class="txt-ok">上次校验：全部通过 (${passed}/${total})</span>`;
            } else {
              state.verifiedAllOK = false;
              $("verify-summary-line").innerHTML = `<span class="txt-err">上次校验：发现 ${failed} 项异常 (${passed}/${total} 通过)</span>`;
            }
            updateTopPkgStatus();
          }

          if (ok && ev.data?.nextSteps) {
            appendConsoleLine("INFO", "提示", ev.data.nextSteps);
          }
        }
      } catch (_) {}
    };
  }

  // ---------- Events ----------
  function bindEvents() {
    document.querySelectorAll(".nav-btn").forEach((btn) => {
      btn.addEventListener("click", () => {
        document.querySelectorAll(".nav-btn").forEach((b) => b.classList.remove("active"));
        document.querySelectorAll(".tab-panel").forEach((p) => p.classList.remove("active"));
        btn.classList.add("active");
        state.activeTab = btn.dataset.tab;
        $("tab-" + state.activeTab).classList.add("active");
        updateTab1CTABar();
      });
    });

    $("global-dryrun").addEventListener("change", (e) => {
      state.dryRun = e.target.checked;
      $("dryrun-banner").classList.toggle("hidden", !state.dryRun);
      updateTab1CTABar();
    });

    $("chk-auto-reboot").addEventListener("change", updateTab1CTABar);
    $("chk-skip-fw").addEventListener("change", updateTab1CTABar);

    $("btn-pick-pkg").addEventListener("click", async () => {
      const res = await api("/api/package/select", {});
      if (res.cancelled) return;
      if (!res.ok) return showToast(res.error || "加载目录失败");
      state.verifyMap = {};
      $("verify-summary-line").textContent = "点击「校验镜像」开始离线全量校验";
      renderPackage(res.package);
      showToast("线刷包已加载");
    });

    $("btn-refresh-dev").addEventListener("click", async () => {
      const res = await api("/api/device/refresh", { includeHealth: true });
      if (res.ok) {
        renderDevice(res.device);
        showToast(res.device.connected ? `已检测到设备 (${res.device.mode})` : "未检测到 Fastboot/ADB 设备");
      }
    });

    document.querySelectorAll("#wipe-segmented .seg-opt").forEach((btn) => {
      btn.addEventListener("click", () => {
        document.querySelectorAll("#wipe-segmented .seg-opt").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        state.wipeData = btn.dataset.wipe === "true";
        $("wipe-warning-box").classList.toggle("hidden", !state.wipeData);
        updateTab1CTABar();
      });
    });

    $("btn-start-full-flash").addEventListener("click", () => {
      if (!state.pkg?.found) return showToast("请先选择完整线刷包目录");
      if (!state.selectedBoot) return showToast("请先选择启动镜像");
      const modeText = state.wipeData ? "双清重刷（将清除全部数据）" : "保留数据覆盖刷入";
      const dryText = state.dryRun ? " · 模拟演练" : "";
      $("modal-summary").textContent = `启动镜像：${state.selectedBoot} · 模式：${modeText}${dryText}`;
      const wipeBox = $("modal-wipe-alert");
      const yesInput = $("modal-yes-input");
      const confirmBtn = $("btn-modal-confirm");
      yesInput.value = "";
      if (state.wipeData && !state.dryRun) {
        wipeBox.classList.remove("hidden");
        confirmBtn.disabled = true;
      } else {
        wipeBox.classList.add("hidden");
        confirmBtn.disabled = false;
      }
      $("confirm-modal").classList.remove("hidden");
    });

    $("modal-yes-input").addEventListener("input", (e) => {
      $("btn-modal-confirm").disabled = e.target.value.trim() !== "YES";
    });
    $("btn-modal-cancel").addEventListener("click", () => $("confirm-modal").classList.add("hidden"));
    $("btn-modal-confirm").addEventListener("click", async () => {
      $("confirm-modal").classList.add("hidden");
      resetStepper();
      setProgress(0, "正在启动完整线刷...");
      const res = await api("/api/flash/full", {
        bootImage: state.selectedBoot,
        wipeData: state.wipeData,
        skipFirmware: $("chk-skip-fw").checked,
        autoReboot: $("chk-auto-reboot").checked,
        dryRun: state.dryRun,
      });
      if (!res.ok) showToast(res.error || "启动失败");
    });

    $("single-boot-select").addEventListener("change", updateSingleBootInspect);
    $("btn-pick-custom-boot").addEventListener("click", async () => {
      const res = await api("/api/file/pick-boot", {});
      if (res.cancelled) return;
      if (!res.ok) return showToast(res.error || "选择镜像失败");
      state.customBoot = res.boot;
      renderSingleBootSelector();
    });
    $("btn-flash-single-boot").addEventListener("click", async () => {
      const bootPath = $("single-boot-select").value;
      if (!bootPath) return showToast("请选择 Boot 镜像");
      const res = await api("/api/flash/boot", {
        bootPath,
        autoReboot: $("chk-sb-reboot").checked,
        dryRun: state.dryRun,
      });
      if (!res.ok) showToast(res.error || "启动失败");
    });

    document.querySelectorAll('#avb-slot-radios input[name="avbSlot"]').forEach((r) => {
      r.addEventListener("change", () => {
        document.querySelectorAll("#avb-slot-radios .radio-card").forEach((c) => c.classList.remove("active"));
        r.closest(".radio-card").classList.add("active");
      });
    });
    $("btn-disable-avb").addEventListener("click", async () => {
      const slotMode = document.querySelector('input[name="avbSlot"]:checked')?.value || "a";
      const res = await api("/api/flash/avb", { slotMode, dryRun: state.dryRun });
      if (!res.ok) showToast(res.error || "启动失败");
    });

    $("btn-slot-a").addEventListener("click", async () => {
      const res = await api("/api/flash/slot", { slot: "a", dryRun: state.dryRun });
      if (!res.ok) showToast(res.error);
    });
    $("btn-slot-b").addEventListener("click", async () => {
      const res = await api("/api/flash/slot", { slot: "b", dryRun: state.dryRun });
      if (!res.ok) showToast(res.error);
    });
    document.querySelectorAll("[data-reboot]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const res = await api("/api/device/reboot", { target: btn.dataset.reboot, via: "auto", dryRun: state.dryRun });
        if (!res.ok) showToast(res.error);
      });
    });

    $("btn-refresh-health").addEventListener("click", async () => {
      const res = await api("/api/adb/health", {});
      if (res.health) renderHealth(res.health);
      if (!res.ok) showToast(res.error || "检测失败");
      else showToast("已刷新设备健康状态");
    });
    $("btn-install-ksu").addEventListener("click", async () => {
      const res = await api("/api/adb/install-ksu", { dryRun: state.dryRun });
      if (!res.ok) showToast(res.error);
    });
    $("btn-install-modules").addEventListener("click", async () => {
      const ids = Array.from(state.selectedModules);
      if (!ids.length) return showToast("请先勾选要安装的模块");
      const res = await api("/api/adb/install-modules", { moduleIds: ids, dryRun: state.dryRun });
      if (!res.ok) showToast(res.error);
    });
    $("btn-disable-old-pogo").addEventListener("click", async () => {
      const res = await api("/api/adb/disable-pogo-usb", { dryRun: state.dryRun });
      if (!res.ok) showToast(res.error);
    });

    $("btn-verify-all").addEventListener("click", async () => {
      state.verifyMap = {};
      state.verifiedAllOK = false;
      updateTopPkgStatus();
      renderVerifyTable();
      const res = await api("/api/verify/all", {});
      if (!res.ok) showToast(res.error);
    });
    $("btn-export-diag").addEventListener("click", async () => {
      const res = await api("/api/diag/export", {});
      if (!res.ok) showToast(res.error);
    });
    document.querySelectorAll("#verify-filter .seg-opt").forEach((btn) => {
      btn.addEventListener("click", () => {
        document.querySelectorAll("#verify-filter .seg-opt").forEach((b) => b.classList.remove("active"));
        btn.classList.add("active");
        state.verifyFilter = btn.dataset.vf;
        renderVerifyTable();
      });
    });

    $("console-toggle-bar").addEventListener("click", () => {
      setDrawerOpen($("console-drawer").classList.contains("collapsed"));
    });
    $("btn-toggle-drawer").addEventListener("click", () => {
      setDrawerOpen($("console-drawer").classList.contains("collapsed"));
    });
    $("btn-stop-task").addEventListener("click", async () => {
      await api("/api/task/cancel", {});
      showToast("已发送停止信号");
    });
    $("btn-copy-log").addEventListener("click", async () => {
      try {
        await navigator.clipboard.writeText(state.logs.join("\n"));
        showToast("日志已复制");
      } catch (_) {
        showToast("复制失败");
      }
    });
    $("btn-clear-log").addEventListener("click", () => {
      state.logs = [];
      $("console-output").innerHTML = "";
    });
    $("btn-open-logs").addEventListener("click", async () => {
      await api("/api/logs/open", {});
    });
  }

  async function init() {
    bindEvents();
    connectSSE();
    const res = await api("/api/state");
    if (res.ok) {
      $("app-version-pill").textContent = res.appVersion || "v2.1.0";
      renderPackage(res.package);
      renderDevice(res.device);
    }
    const devRes = await api("/api/device/refresh", { includeHealth: false });
    if (devRes.ok) renderDevice(devRes.device);
  }

  init();
})();
