"use strict";

let profiles;
let scanProfile;
let profileLoading = false;
let profileWritePending = false;
let queuedProfileLoad = null;
let loadedProfile = "";

function syncProfileControls() {
  const unavailable = profileLoading || profileWritePending || !profiles || latest.Busy || latest.Closing || closing || closed;
  el("save-profile").disabled = el("restore-profile").disabled = Boolean(unavailable);
  el("profiles").disabled = Boolean(profileWritePending || latest.Closing || closing || closed);
  el("profile-name").disabled = Boolean(unavailable);
  for (const field of el("profile-fields").querySelectorAll("[data-setting]")) field.disabled = Boolean(unavailable);
}
const profileSections = {
  scope:"Scan scope", naming:"Naming preferences", evidence:"Evidence depth",
  ai:"Local AI", resources:"Computer resources", recovery:"Uncertainty and recovery",
  cache:"Cache and reassessment", execution:"Execution permissions"
};
const settingsLists = new Set(["include_extensions","exclude_extensions","include_paths","exclude_paths","selected_paths","protected","auto_kinds"]);

function attachCacheManagement(section) {
  const status = document.createElement("p");
  status.setAttribute("role", "status");
  status.textContent = "Open to inspect cache storage.";
  const row = document.createElement("label");
  row.className = "setting-field";
  const label = document.createElement("span");
  label.textContent = "Cache retention in hours (0 = keep indefinitely)";
  const hours = document.createElement("input");
  hours.type = "number"; hours.min = "0"; hours.max = "8760"; hours.step = "1"; hours.value = "2160"; hours.required = true;
  row.append(label,hours);
  const help = document.createElement("p");
  help.textContent = "Global cache setting, independent of scan profiles. Expired assessment entries and derived semantic vectors are removed when saving retention, at app startup, or before a new scan. Searchable evidence, saved runs, original files, and installed models are retained.";
  const buttons = document.createElement("div");
  buttons.className = "actions";
  let pending = false;
  async function request(payload) {
    if (pending) return;
    pending = true;
    const controls = buttons.querySelectorAll("button");
    controls.forEach(b => b.disabled = true);
    try {
      const response = await fetch("/api/cache", payload ? {
        method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload)
      } : {cache:"no-store",signal:AbortSignal.timeout(10000)});
      if (!response.ok) throw new Error((await response.text()).trim());
      const value = await response.json();
      status.textContent = value.entries.toLocaleString() + " cached entries · " + (value.bytes / 1048576).toFixed(2) + " MiB";
      hours.value = String(value.retention_hours);
    } catch (err) { status.textContent = err.message; }
    finally { pending = false; controls.forEach(b => b.disabled = false); }
  }
  function button(text, handler) {
    const b = document.createElement("button"); b.type = "button"; b.className = "secondary"; b.textContent = text; b.onclick = handler; buttons.append(b);
  }
  button("Refresh cache size", () => request());
  button("Save retention", () => {
    if (!hours.reportValidity()) return;
    request({action:"set-retention",retention_hours:Number(hours.value)});
  });
  button("Clear model assessments", () => {
    if (window.confirm("Clear cached naming and folder-topic assessments, while keeping extracted evidence and OCR?")) request({action:"clear-assessments"});
  });
  button("Clear Cache", () => {
    if (window.confirm("Clear all cached file evidence and assessments? Original files and saved runs are not deleted.")) request({action:"clear-all"});
  });
  button("Clear selected run's saved evidence", () => {
    const job = latest.Job;
    if (!job) { status.textContent = "Select a saved run first."; return; }
    if (window.confirm("Delete the searchable evidence of the currently selected saved run? This does not remove its review results or source files.")) request({action:"clear-run-evidence",job});
  });
  button("Clear selected run's semantic vectors", () => {
    const job = latest.Job;
    if (!job) { status.textContent = "Select a saved run first."; return; }
    if (window.confirm("Clear derived semantic vectors for this saved run? Extracted evidence and file operation history are retained.")) request({action:"clear-semantic-vectors",job});
  });
  button("Clear selected run's model diagnostics", () => {
    const job = latest.Job;
    if (!job) { status.textContent = "Select a saved run first."; return; }
    if (window.confirm("Permanently delete saved model prompts and responses for this run? Review results, timing summaries, journal and source files are retained.")) request({action:"clear-model-traces",job});
  });
  section.addEventListener("toggle", () => { if (section.open) request(); });
  section.append(status,row,help,buttons);
}

function populateSettings(data, profile) {
  const nodes = [];
  for (const [group, label] of Object.entries(profileSections)) {
    const section = document.createElement("details");
    const summary = document.createElement("summary");
    summary.textContent = label;
    section.append(summary);
    section.dataset.settingGroup = group;
    for (const key of Object.keys(data.defaults[group])) {
      const field = group + "." + key;
      const spec = data.fields[field];
      const value = data.effective[group][key];
      const row = document.createElement("label");
      row.className = "setting-field";
      const caption = document.createElement("span");
      caption.textContent = spec.label;
      let input;
      if (spec.values) {
        input = document.createElement("select");
        for (const option of spec.values) input.add(new Option(option.trim() ? option : "(spaces)", option));
        input.value = value;
      } else if (settingsLists.has(key) || key === "instructions" || key === "spelling") {
        input = document.createElement("textarea");
        input.rows = 2;
        input.value = settingsLists.has(key) ? (value || []).join("\n") : key === "spelling" ? JSON.stringify(value || {}) : value;
        if (settingsLists.has(key)) input.placeholder = "One entry per line";
      } else {
        input = document.createElement("input");
        input.type = typeof value === "number" ? "number" : typeof value === "boolean" ? "checkbox" : "text";
        if (input.type === "checkbox") input.checked = value;
        else input.value = value;
        if (spec.min !== undefined) {input.min = spec.min; input.max = spec.max;}
      }
      input.dataset.setting = field;
      row.append(caption,input);
      section.append(row);
    }
    if (group === "cache") attachCacheManagement(section);
    nodes.push(section);
  }
  el("profile-fields").replaceChildren(...nodes);
  if (typeof displaySettingsCategory === "function") displaySettingsCategory();
  el("profiles").replaceChildren(...data.profiles.map(name => new Option(name,name)));
  el("profiles").value = profile || data.active;
  el("profile-name").value = profile || data.active;
  const ai = data.effective.ai.model === "off" || data.effective.ai.invoke === "never" ? "Local AI is off." :
    `Configured model: ${data.configured_model}${data.model_ready ? " (ready)" : " (download needed)"}.`;
  el("profile-effective").textContent = `Active profile: ${data.active}. ${ai} ${data.when_effective}`;
}

async function loadSettings(profile = "", setScan = false) {
  // Keep the newest requested form rather than discarding clicks while loading.
  queuedProfileLoad = {profile, setScan: setScan || Boolean(queuedProfileLoad?.setScan)};
  if (profileLoading) return;
  profileLoading = true;
  syncProfileControls();
  try {
    while (queuedProfileLoad) {
      const request = queuedProfileLoad;
      queuedProfileLoad = null;
      try {
        // Active scan defaults and the profile being edited are separate authorities.
        const read = async name => {
          const response = await fetch("/api/settings?" + new URLSearchParams({profile:name}), {cache:"no-store", signal:AbortSignal.timeout(5000)});
          if (!response.ok) throw new Error((await response.text()).trim());
          return response.json();
        };
        if (request.setScan) {
          const active = await read("");
          scanProfile = active;
          resetScanOptions();
          if (latest.Phase) render(latest);
          if (!request.profile && !queuedProfileLoad) {
            populateSettings(active, "");
            profiles = active;
            loadedProfile = active.active;
          }
          if (!request.profile || queuedProfileLoad) continue;
        }
        const data = await read(request.profile);
        if (queuedProfileLoad) continue;
        populateSettings(data, request.profile);
        profiles = data;
        loadedProfile = request.profile || data.active;
      } catch (err) {
        if (!queuedProfileLoad) {
          if (profiles) el("profiles").value = loadedProfile;
          notice(err.message);
        }
      }
    }
  } finally {
    profileLoading = false;
    syncProfileControls();
  }
}

function bindSettingsControls() {
  syncProfileControls();
  el("profiles").onchange = () => loadSettings(el("profiles").value);
  el("restore-profile").onclick = async () => {
    if (!profiles || el("restore-profile").disabled) return;
    profileWritePending = true;
    syncProfileControls();
    try {
      if (await action("restore-profile", {profile:loadedProfile, revision:profiles.revision})) await loadSettings("",true);
    } finally {
      profileWritePending = false;
      syncProfileControls();
    }
  };
  el("save-profile").onclick = async () => {
    if (!profiles || el("save-profile").disabled) return;
    const settings = structuredClone(profiles.effective);
    try {
      for (const field of el("profile-fields").querySelectorAll("[data-setting]")) {
        const [group,key] = field.dataset.setting.split(".");
        if (!field.checkValidity()) {field.reportValidity();return;}
        settings[group][key] = settingsLists.has(key) ? field.value.split("\n").map(x=>x.trim()).filter(Boolean) :
          key === "spelling" ? JSON.parse(field.value || "{}") : field.type === "checkbox" ? field.checked :
          field.type === "number" ? Number(field.value) : field.value;
      }
      const name = el("profile-name").value.trim();
      profileWritePending = true;
      syncProfileControls();
      if (await action("save-profile", {profile:name, revision:profiles.revision, settings, activate:true})) await loadSettings("",true);
    } catch (err) {notice(err.message);}
    finally {
      profileWritePending = false;
      syncProfileControls();
    }
  };
}
