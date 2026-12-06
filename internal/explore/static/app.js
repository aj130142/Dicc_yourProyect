"use strict";

const state = {
  snapshot: null,
  byId: new Map(),
  q: "",
  estado: "",
  cat: "",
  route: { name: "home" },
  expanded: new Set(),
};

const $ = (selector) => document.querySelector(selector);

boot();

async function boot() {
  try {
    state.snapshot = await fetchSnapshot();
  } catch (err) {
    renderFatal(err);
    return;
  }
  state.byId = new Map(state.snapshot.keys.map((key) => [key.id, key]));
  fillEstados();
  parseHash();
  render();

  window.addEventListener("hashchange", () => {
    parseHash();
    render();
  });
  $("#search").addEventListener("input", onSearchInput);
  $("#estado").addEventListener("change", onEstadoChange);
  $("#clear").addEventListener("click", clearAll);
  $("#reload").addEventListener("click", () => location.reload());
  $("#back").addEventListener("click", () => history.back());
  $("#forward").addEventListener("click", () => history.forward());
  document.addEventListener("keydown", onKeydown);
}

async function fetchSnapshot() {
  const res = await fetch("/api/snapshot", { headers: { Accept: "application/json" } });
  if (!res.ok) {
    let message = "HTTP " + res.status;
    try {
      const body = await res.json();
      if (body && body.error) message = body.error;
    } catch (_) {
      // la respuesta de error no era JSON
    }
    throw new Error(message);
  }
  return res.json();
}

function fillEstados() {
  const select = $("#estado");
  select.replaceChildren(el("option", { value: "", text: "Todos los estados" }));
  for (const estado of state.snapshot.estados) {
    select.append(el("option", { value: estado, text: estadoLabel(estado) }));
  }
  select.append(el("option", { value: "__none", text: "Sin estado" }));
}

function parseHash() {
  const raw = (location.hash || "").replace(/^#\/?/, "");
  const [pathPart, queryPart = ""] = raw.split("?");
  const parts = pathPart.split("/").filter(Boolean);
  const qs = new URLSearchParams(queryPart);

  state.q = qs.get("q") || "";
  state.estado = qs.get("estado") || "";
  state.cat = qs.get("cat") || "";
  if (state.estado && !state.snapshot.estados.includes(state.estado) && state.estado !== "__none") {
    state.estado = "";
  }

  const [kind, value] = parts;
  if (kind === "key" && value) {
    state.route = { name: "key", id: decodeURIComponent(value) };
  } else if (kind === "concept" && value) {
    state.route = { name: "concept", id: decodeURIComponent(value) };
  } else if (kind === "doc" && value) {
    state.route = { name: "doc", path: decodeURIComponent(value) };
  } else if (kind === "docs") {
    state.route = { name: "docs" };
  } else {
    state.route = { name: "home" };
  }

  if (state.route.name === "concept") {
    state.cat = state.route.id;
  }
  ensureAncestors();
}

function ensureAncestors() {
  let id = "";
  if (state.route.name === "key") {
    const key = state.byId.get(state.route.id);
    id = key ? key.category : "";
  } else if (state.route.name === "concept") {
    id = state.route.id;
  }
  if (!id) return;
  const segs = id.split(".");
  for (let i = 1; i <= segs.length; i++) {
    state.expanded.add(segs.slice(0, i).join("."));
  }
}

function hashFor(route, filters) {
  let path = "";
  if (route.name === "key") path = "key/" + encodeURIComponent(route.id);
  else if (route.name === "concept") path = "concept/" + encodeURIComponent(route.id);
  else if (route.name === "doc") path = "doc/" + encodeURIComponent(route.path);
  else if (route.name === "docs") path = "docs";

  const qs = new URLSearchParams();
  if (filters.q) qs.set("q", filters.q);
  if (filters.estado) qs.set("estado", filters.estado);
  if (filters.cat) qs.set("cat", filters.cat);
  const query = qs.toString();
  return "#/" + path + (query ? "?" + query : "");
}

function currentFilters() {
  return { q: state.q, estado: state.estado, cat: state.cat };
}

function render() {
  if (!state.snapshot) return;
  const search = $("#search");
  if (search.value !== state.q) search.value = state.q;
  $("#estado").value = state.estado;
  renderClear();
  renderBanner();
  renderTree();
  renderContent();
  renderContext();
}

function renderFiltersOnly() {
  renderClear();
  renderBanner();
  renderContent();
  renderContext();
}

function renderClear() {
  $("#clear").hidden = !(state.q || state.estado || state.cat);
}

function renderBanner() {
  const banner = $("#banner");
  const counts = state.snapshot.counts;
  if (!counts.errors && !counts.warnings) {
    banner.hidden = true;
    banner.replaceChildren();
    return;
  }
  const parts = [];
  if (counts.errors) parts.push(plural(counts.errors, "error", "errores"));
  if (counts.warnings) parts.push(plural(counts.warnings, "warning", "warnings"));
  banner.hidden = false;
  banner.className = "banner " + (counts.errors ? "error" : "warning");
  banner.replaceChildren(
    el("strong", { text: "Proyecto con diagnósticos: " + parts.join(" y ") + "." }),
    el("span", { text: " La vista puede estar incompleta." }),
    diagnosticsDetails()
  );
}

function diagnosticsDetails() {
  const diagnostics = state.snapshot.diagnostics;
  if (!diagnostics.length) return null;
  return el(
    "details",
    {},
    el("summary", { text: `Ver ${plural(diagnostics.length, "diagnóstico", "diagnósticos")}` }),
    el(
      "ul",
      { class: "diag-list" },
      diagnostics.map((diag) =>
        el(
          "li",
          { class: "diag " + diag.severity },
          el("code", { text: diag.code }),
          el("span", { text: diag.message }),
          diag.file
            ? el("span", { class: "muted", text: ` — ${diag.file}${diag.line ? ":" + diag.line : ""}` })
            : null,
          diag.hints && diag.hints.length ? el("div", { class: "hint", text: diag.hints.join(" ") }) : null
        )
      )
    )
  );
}

function renderTree() {
  const side = $("#sidebar");
  side.replaceChildren();

  side.append(
    el(
      "nav",
      { class: "sidebar-nav" },
      navLink("Inicio", "#/" + querySuffix(), state.route.name === "home" && !state.cat),
      state.snapshot.counts.unclassified > 0
        ? navLink(
            `Sin clasificar (${state.snapshot.counts.unclassified})`,
            "#/concept/__unclassified" + querySuffix(),
            state.cat === "__unclassified"
          )
        : null,
      navLink(`Documentos (${state.snapshot.counts.docs})`, "#/docs" + querySuffix(), state.route.name === "docs")
    )
  );

  const counts = new Map();
  for (const key of state.snapshot.keys) {
    if (!key.classified) continue;
    const segs = key.id.split(".");
    for (let i = 1; i <= Math.min(segs.length, 3); i++) {
      const prefix = segs.slice(0, i).join(".");
      counts.set(prefix, (counts.get(prefix) || 0) + 1);
    }
  }

  const tree = el("div", { class: "tree" });
  for (const domain of state.snapshot.taxonomy.domains) {
    tree.append(domainNode(domain, counts));
  }
  if (!state.snapshot.taxonomy.domains.length) {
    tree.append(el("p", { class: "muted small", text: "Sin taxonomía declarada." }));
  }
  side.append(tree);
}

function navLink(label, href, active) {
  return el("a", { class: "nav-link" + (active ? " active" : ""), href, text: label });
}

function querySuffix() {
  const qs = new URLSearchParams();
  if (state.q) qs.set("q", state.q);
  if (state.estado) qs.set("estado", state.estado);
  const query = qs.toString();
  return query ? "?" + query : "";
}

function domainNode(domain, counts) {
  const expanded = state.expanded.has(domain.id);
  return el(
    "div",
    { class: "node" },
    nodeRow(domain, counts.get(domain.id) || 0, expanded, true, 0),
    expanded
      ? el(
          "div",
          { class: "children" },
          domain.subdomains.map((sub) => subdomainNode(sub, counts))
        )
      : null
  );
}

function subdomainNode(sub, counts) {
  const expanded = state.expanded.has(sub.id);
  return el(
    "div",
    { class: "node" },
    nodeRow(sub, counts.get(sub.id) || 0, expanded, true, 1),
    expanded
      ? el(
          "div",
          { class: "children" },
          sub.concepts.map((concept) => conceptNode(concept, counts))
        )
      : null
  );
}

function conceptNode(concept, counts) {
  return el("div", { class: "node" }, nodeRow(concept, counts.get(concept.id) || 0, false, false, 2));
}

function nodeRow(item, count, expanded, hasChildren, depth) {
  const key = currentKey();
  const active = state.cat === item.id;
  const inPath = key && key.category && (key.id === item.id || key.id.startsWith(item.id + "."));
  const caret = hasChildren
    ? el("button", {
        class: "caret" + (expanded ? " open" : ""),
        type: "button",
        "aria-label": (expanded ? "Contraer " : "Expandir ") + item.name,
        "aria-expanded": expanded ? "true" : "false",
        text: "▸",
        onclick: (event) => {
          event.stopPropagation();
          if (state.expanded.has(item.id)) state.expanded.delete(item.id);
          else state.expanded.add(item.id);
          renderTree();
        },
      })
    : el("span", { class: "caret-space" });

  const link = el(
    "a",
    {
      class: "node-link" + (active ? " active" : "") + (inPath ? " in-path" : ""),
      href: hashFor({ name: "concept", id: item.id }, { q: state.q, estado: state.estado, cat: item.id }),
      title: item.desc || item.id,
    },
    el("span", { class: "node-name", text: item.name }),
    count ? el("span", { class: "count", text: String(count) }) : null
  );

  return el("div", { class: "node-row depth-" + depth }, caret, link);
}

function currentKey() {
  return state.route.name === "key" ? state.byId.get(state.route.id) : null;
}

function renderContent() {
  const content = $("#content");
  switch (state.route.name) {
    case "key":
      renderKeyView(content, state.route.id);
      break;
    case "doc":
      renderDocView(content, state.route.path);
      break;
    case "docs":
      renderDocsView(content);
      break;
    case "concept":
      renderCategoryView(content, state.route.id);
      break;
    default:
      if (state.q || state.estado) renderResultsView(content, filteredKeys(), "Resultados");
      else if (state.cat) renderCategoryView(content, state.cat);
      else renderHome(content);
  }
}

function renderHome(content) {
  const snapshot = state.snapshot;
  const counts = snapshot.counts;
  const nodes = [
    el(
      "div",
      { class: "page-head" },
      el("h1", { text: "Explorador de dicc" }),
      el("p", { class: "muted", text: "Taxonomía, fichas y dependencias del proyecto. Solo lectura." })
    ),
    el(
      "div",
      { class: "cards" },
      card("Keys", counts.keys, "Fichas declaradas"),
      card("Clasificadas", counts.classified, "Dentro de dicc.toml"),
      card("Sin clasificar", counts.unclassified, "Fuera de la taxonomía", counts.unclassified ? "warn" : ""),
      card("Documentos", counts.docs, `${counts.manual} manuales, ${counts.orphans} huérfanos`),
      card(
        "Diagnósticos",
        counts.errors + counts.warnings,
        `${counts.errors} errores, ${counts.warnings} warnings`,
        counts.errors ? "error" : ""
      )
    ),
  ];

  if (!snapshot.taxonomy.present) {
    nodes.push(notice("No se encontró dicc.toml. Las fichas se muestran sin clasificar. Corré dicc init.", "error"));
  } else if (snapshot.taxonomy.empty) {
    nodes.push(notice("dicc.toml no declara conceptos todavía.", "warn"));
  }

  if (!counts.keys) {
    nodes.push(emptyState("Todavía no hay fichas", "Agregá directivas //dicc:key al código y recargá la página."));
  } else {
    nodes.push(
      el(
        "section",
        { class: "block" },
        el("h2", { text: "Cómo navegar" }),
        el(
          "ul",
          { class: "tips" },
          el("li", { text: "Buscá por descripción aunque no conozcas la key." }),
          el("li", { text: "Expandí el árbol para recorrer la taxonomía." }),
          el("li", { text: "En una ficha, seguí las dependencias con un click." }),
          el("li", { text: "Usá / para buscar, Esc para limpiar y Enter para abrir el primer resultado." })
        )
      )
    );
  }
  content.replaceChildren(...nodes);
}

function renderResultsView(content, keys, title) {
  const nodes = [
    el(
      "div",
      { class: "page-head" },
      el("h1", { text: `${title} (${keys.length})` }),
      filterLine()
    ),
  ];
  if (!keys.length) {
    nodes.push(emptyState("Sin coincidencias", "Probá con otra descripción, key o filtro."));
  } else {
    nodes.push(keyList(keys));
  }
  content.replaceChildren(...nodes);
}

function renderCategoryView(content, id) {
  if (id === "__unclassified") {
    renderResultsView(content, filteredKeys(), "Sin clasificar");
    return;
  }
  const info = categoryInfo(id);
  if (!info) {
    content.replaceChildren(
      emptyState("Categoría inexistente", `No hay ninguna categoría declarada con el id ${id}.`)
    );
    return;
  }
  const keys = filteredKeys();
  const filter = state.q || state.estado ? " con los filtros actuales" : "";
  const nodes = [
    el(
      "div",
      { class: "page-head" },
      categoryBreadcrumb(id),
      el("h1", { text: info.name }),
      el("code", { class: "muted", text: id }),
      info.desc ? el("p", { text: info.desc }) : null,
      el("p", { class: "muted", text: `${plural(keys.length, "ficha", "fichas")}${filter}` })
    ),
  ];
  if (!keys.length) {
    nodes.push(emptyState("Sin fichas en esta categoría", "Probá quitando los filtros o declarando keys en este concepto."));
  } else {
    nodes.push(keyList(keys));
  }
  content.replaceChildren(...nodes);
}

function renderKeyView(content, id) {
  const key = state.byId.get(id);
  if (!key) {
    content.replaceChildren(
      emptyState("La ficha no existe", `No hay ninguna key declarada con el id ${id}.`),
      el("p", {}, el("a", { href: hashFor({ name: "home" }, {}), text: "Volver al inicio" }))
    );
    return;
  }
  const nodes = [
    el(
      "div",
      { class: "page-head" },
      key.category ? categoryBreadcrumb(key.category) : null,
      el("h1", { text: key.desc || key.id }),
      el(
        "div",
        { class: "key-meta" },
        el("code", { text: key.id }),
        key.estado ? el("span", { class: "badge", text: estadoLabel(key.estado) }) : null,
        key.fase ? el("span", { class: "badge", text: "fase " + key.fase }) : null,
        !key.classified ? el("span", { class: "badge warn", text: "sin clasificar" }) : null
      ),
      !key.desc ? notice("La ficha no tiene descripción.", "warn") : null
    ),
    section("Origen", originBlock(key)),
  ];
  if (key.notas && key.notas.length) {
    nodes.push(section("Notas", el("ul", { class: "notes" }, key.notas.map((nota) => el("li", { text: nota })))));
  }
  if (key.vars && key.vars.length) {
    nodes.push(section("Variables", varsTable(key.vars)));
  }
  if (key.assets && key.assets.length) {
    nodes.push(
      section("Assets", el("ul", { class: "notes" }, key.assets.map((asset) => el("li", {}, el("code", { text: asset })))))
    );
  }
  if (key.deps && key.deps.length) {
    nodes.push(section("Dependencias", depsList(key.deps)));
  }
  content.replaceChildren(...nodes);
}

function renderDocView(content, path) {
  const doc = state.snapshot.docs.find((item) => item.path === path);
  if (!doc) {
    content.replaceChildren(
      emptyState("El documento no existe", `No hay ningún archivo ${path} dentro de dicc/.`)
    );
    return;
  }
  const nodes = [
    el(
      "div",
      { class: "page-head" },
      el("h1", { text: doc.path }),
      el(
        "div",
        { class: "key-meta" },
        el("span", { class: "badge " + doc.kind, text: docKindLabel(doc.kind) })
      )
    ),
  ];
  if (doc.kind === "generated") {
    nodes.push(notice("Documento generado desde el modelo; su contenido se ve en las fichas.", "warn"));
  } else {
    nodes.push(el("pre", { class: "doc-raw", text: doc.content || "(vacío)" }));
    if (doc.truncated) nodes.push(notice("Contenido truncado a 256 KiB.", "warn"));
  }
  content.replaceChildren(...nodes);
}

function renderDocsView(content) {
  const docs = state.snapshot.docs;
  const groups = [
    { kind: "generated", title: "Generados", note: "Los produce dicc index; se reconstruyen desde el modelo." },
    { kind: "orphan", title: "Huérfanos", note: "Tienen el marcador de dicc pero no corresponden al modelo actual." },
    { kind: "manual", title: "Manuales", note: "Archivos escritos a mano; no son fuente del índice." },
  ];
  const nodes = [
    el(
      "div",
      { class: "page-head" },
      el("h1", { text: "Documentos" }),
      el("p", { class: "muted", text: "Archivos .md dentro de dicc/, separados por origen." }),
      el("p", {
        class: "muted small",
        text: "Salida legacy de dicc index; la vista principal no depende de estos archivos.",
      })
    ),
  ];
  if (!docs.length) {
    nodes.push(emptyState("No hay documentos", "dicc/ está vacío o no existe. Corré dicc index para generarlos."));
  }
  for (const group of groups) {
    const items = docs.filter((doc) => doc.kind === group.kind);
    if (!items.length) continue;
    nodes.push(
      el(
        "section",
        { class: "block" },
        el("h2", { text: `${group.title} (${items.length})` }),
        el("p", { class: "muted small", text: group.note }),
        el(
          "ul",
          { class: "key-list" },
          items.map((doc) => {
            const badge = el("span", { class: "badge " + doc.kind, text: docKindLabel(doc.kind) });
            if (doc.kind === "generated") {
              return el(
                "li",
                {},
                el(
                  "div",
                  { class: "key-row" },
                  badge,
                  el("span", { class: "key-id", text: doc.path }),
                  el("span", { class: "key-desc", text: "se regenera con dicc index" })
                )
              );
            }
            return el(
              "li",
              {},
              el(
                "a",
                { class: "key-row", href: hashFor({ name: "doc", path: doc.path }, currentFilters()) },
                badge,
                el("span", { class: "key-id", text: doc.path })
              )
            );
          })
        )
      )
    );
  }
  content.replaceChildren(...nodes);
}

function renderContext() {
  const context = $("#context");
  context.replaceChildren(el("h2", { class: "context-head", text: "Contexto" }));

  if (state.route.name === "key") {
    const key = state.byId.get(state.route.id);
    if (!key) return;
    if (key.category) context.append(categoryBreadcrumb(key.category));
    context.append(
      facts([
        ["Tipo", "Key"],
        [
          "Categoría",
          key.category
            ? el("a", {
                href: hashFor({ name: "concept", id: key.category }, { q: state.q, estado: state.estado, cat: key.category }),
                text: key.category,
              })
            : "sin clasificar",
        ],
        ["Estado", key.estado ? estadoLabel(key.estado) : "—"],
        ["Fase", key.fase || "—"],
        ["Origen", el("code", { text: `${key.origin.file}:${key.origin.line}` })],
        ["Dependencias", String((key.deps || []).length)],
        ["Variables", String((key.vars || []).length)],
        ["Assets", String((key.assets || []).length)],
      ])
    );
    return;
  }

  if (state.route.name === "concept") {
    const id = state.route.id;
    if (id === "__unclassified") {
      context.append(el("p", { class: "muted", text: "Fichas que no pertenecen a ningún concepto declarado." }));
      return;
    }
    const info = categoryInfo(id);
    if (!info) {
      context.append(el("p", { class: "muted", text: "Categoría inexistente." }));
      return;
    }
    context.append(categoryBreadcrumb(id));
    context.append(
      facts([
        ["Tipo", info.kind],
        ["Fichas", String(filteredKeys().length)],
        ["Descripción", info.desc || "—"],
      ])
    );
    return;
  }

  if (state.route.name === "doc") {
    const doc = state.snapshot.docs.find((item) => item.path === state.route.path);
    if (!doc) return;
    context.append(
      facts([
        ["Tipo", docKindLabel(doc.kind)],
        ["Ruta", el("code", { text: doc.path })],
        ["Tamaño", doc.truncated ? "truncado" : "completo"],
      ])
    );
    return;
  }

  if (state.route.name === "docs") {
    context.append(el("p", { class: "muted", text: "Documentos de dicc/ clasificados por origen." }));
    return;
  }

  const taxonomy = state.snapshot.taxonomy;
  let subdomains = 0;
  let concepts = 0;
  for (const domain of taxonomy.domains) {
    subdomains += domain.subdomains.length;
    for (const subdomain of domain.subdomains) concepts += subdomain.concepts.length;
  }
  context.append(
    facts([
      ["Dominios", String(taxonomy.domains.length)],
      ["Subdominios", String(subdomains)],
      ["Conceptos", String(concepts)],
      ["Keys", String(state.snapshot.counts.keys)],
    ])
  );
  context.append(
    el(
      "section",
      { class: "block" },
      el("h2", { text: "Atajos" }),
      el(
        "ul",
        { class: "tips" },
        el("li", {}, el("kbd", { text: "/" }), " buscar"),
        el("li", {}, el("kbd", { text: "Esc" }), " limpiar"),
        el("li", {}, el("kbd", { text: "Enter" }), " abrir el primer resultado")
      )
    )
  );
  context.append(el("p", { class: "muted small", text: "Vista de solo lectura: no modifica el proyecto." }));
}

function categoryBreadcrumb(id) {
  const segs = id.split(".");
  const nodes = [];
  for (let i = 0; i < segs.length; i++) {
    const prefix = segs.slice(0, i + 1).join(".");
    if (i) nodes.push(el("span", { class: "sep", text: " › " }));
    nodes.push(
      el("a", {
        href: hashFor({ name: "concept", id: prefix }, { q: state.q, estado: state.estado, cat: prefix }),
        text: segs[i],
      })
    );
  }
  return el("nav", { class: "breadcrumb" }, nodes);
}

function categoryInfo(id) {
  for (const domain of state.snapshot.taxonomy.domains) {
    if (domain.id === id) return { kind: "Dominio", name: domain.name, desc: domain.desc };
    for (const subdomain of domain.subdomains) {
      if (subdomain.id === id) return { kind: "Subdominio", name: subdomain.name, desc: subdomain.desc };
      for (const concept of subdomain.concepts) {
        if (concept.id === id) return { kind: "Concepto", name: concept.name, desc: concept.desc };
      }
    }
  }
  return null;
}

function filteredKeys() {
  const q = norm(state.q);
  return state.snapshot.keys.filter((key) => {
    if (state.cat === "__unclassified") {
      if (key.classified) return false;
    } else if (state.cat) {
      const under = key.id === state.cat || key.id.startsWith(state.cat + ".");
      if (!key.classified || !under) return false;
    }
    if (state.estado === "__none") {
      if (key.estado) return false;
    } else if (state.estado && key.estado !== state.estado) {
      return false;
    }
    if (q && !(norm(key.id).includes(q) || norm(key.desc).includes(q))) return false;
    return true;
  });
}

function keyList(keys) {
  return el(
    "ul",
    { class: "key-list" },
    keys.map((key) =>
      el(
        "li",
        {},
        el(
          "a",
          { class: "key-row", href: hashFor({ name: "key", id: key.id }, currentFilters()) },
          el("span", { class: "key-id", text: key.id }),
          el("span", { class: "key-desc", text: key.desc || "Sin descripción" }),
          key.estado ? el("span", { class: "badge", text: estadoLabel(key.estado) }) : null,
          !key.classified ? el("span", { class: "badge warn", text: "sin clasificar" }) : null
        )
      )
    )
  );
}

function originBlock(key) {
  const text = `${key.origin.file}:${key.origin.line}`;
  const button = el("button", {
    class: "secondary small",
    type: "button",
    text: "Copiar",
    onclick: () => copyText(text, button),
  });
  return el(
    "div",
    { class: "origin" },
    el("code", { text }),
    button,
    key.origin.symbol ? el("span", { class: "muted", text: "(" + key.origin.symbol + ")" }) : null
  );
}

function depsList(deps) {
  return el(
    "ul",
    { class: "deps" },
    deps.map((dep) => {
      const target = state.byId.get(dep);
      return el(
        "li",
        {},
        target
          ? el("a", { href: hashFor({ name: "key", id: dep }, currentFilters()), text: dep })
          : el("span", { class: "missing", title: "La dependencia no existe (D009)", text: dep + " (no existe)" })
      );
    })
  );
}

function varsTable(vars) {
  return el(
    "table",
    { class: "vars" },
    el("thead", {}, el("tr", {}, el("th", { text: "Nombre" }), el("th", { text: "Descripción" }))),
    el(
      "tbody",
      {},
      vars.map((variable) =>
        el("tr", {}, el("td", { text: variable.name }), el("td", { text: variable.desc || "—" }))
      )
    )
  );
}

function section(title, ...body) {
  return el("section", { class: "block" }, el("h2", { text: title }), ...body);
}

function filterLine() {
  const parts = [];
  if (state.q) parts.push(`texto “${state.q}”`);
  if (state.estado) parts.push(`estado ${estadoLabel(state.estado)}`);
  if (state.cat) parts.push(`categoría ${state.cat}`);
  return parts.length ? el("p", { class: "muted small", text: "Filtros: " + parts.join(" · ") }) : null;
}

function card(label, value, detail, tone = "") {
  return el(
    "div",
    { class: "card" + (tone ? " " + tone : "") },
    el("div", { class: "card-value", text: String(value) }),
    el("div", { class: "card-label", text: label }),
    detail ? el("div", { class: "card-detail", text: detail }) : null
  );
}

function notice(text, tone) {
  return el("div", { class: "notice " + (tone || "warn"), text });
}

function emptyState(title, detail) {
  return el("div", { class: "empty" }, el("h2", { text: title }), el("p", { text: detail }));
}

function facts(rows) {
  const nodes = [];
  for (const [label, value] of rows) {
    nodes.push(el("dt", { text: label }), el("dd", {}, value));
  }
  return el("dl", { class: "facts" }, nodes);
}

function onSearchInput(event) {
  const previous = state.route.name;
  state.q = event.target.value;
  const route = ["key", "doc", "docs"].includes(previous) ? { name: "home" } : state.route;
  history.replaceState(null, "", hashFor(route, currentFilters()));
  parseHash();
  renderFiltersOnly();
  if (previous === "key") renderTree();
}

function onEstadoChange(event) {
  const previous = state.route.name;
  state.estado = event.target.value;
  const route = ["key", "doc", "docs"].includes(previous) ? { name: "home" } : state.route;
  history.replaceState(null, "", hashFor(route, currentFilters()));
  parseHash();
  renderFiltersOnly();
  if (previous === "key") renderTree();
}

function clearAll() {
  state.q = "";
  state.estado = "";
  state.cat = "";
  history.replaceState(null, "", hashFor({ name: "home" }, {}));
  parseHash();
  render();
  $("#search").focus();
}

function clearQuery() {
  if (!state.q && !state.estado) {
    $("#search").blur();
    return;
  }
  state.q = "";
  state.estado = "";
  const route = state.cat ? { name: "concept", id: state.cat } : { name: "home" };
  history.replaceState(null, "", hashFor(route, { q: "", estado: "", cat: state.cat }));
  parseHash();
  render();
}

function onKeydown(event) {
  const target = event.target;
  const typing =
    target && (target.tagName === "INPUT" || target.tagName === "TEXTAREA" || target.tagName === "SELECT");

  if (event.key === "/" && !typing) {
    event.preventDefault();
    const search = $("#search");
    search.focus();
    search.select();
    return;
  }

  if (event.key === "Escape") {
    if (state.q || state.estado) {
      event.preventDefault();
      clearQuery();
    } else if (typing) {
      target.blur();
    }
    return;
  }

  if (event.key === "Enter" && target === $("#search")) {
    const first = document.querySelector("#content a.key-row");
    if (first) {
      event.preventDefault();
      first.click();
    }
  }
}

async function copyText(text, button) {
  const previous = button.textContent;
  try {
    await navigator.clipboard.writeText(text);
    button.textContent = "Copiado";
  } catch (_) {
    button.textContent = "No se pudo";
  }
  setTimeout(() => {
    button.textContent = previous;
  }, 1200);
}

function renderFatal(err) {
  $("#banner").hidden = true;
  $("#content").replaceChildren(
    el(
      "div",
      { class: "empty" },
      el("h1", { text: "No se pudo cargar el proyecto" }),
      el("p", { text: String(err.message || err) }),
      el("p", { class: "muted", text: "Corré dicc check y recargá la página." })
    )
  );
  $("#sidebar").replaceChildren();
  $("#context").replaceChildren();
}

function estadoLabel(estado) {
  if (estado === "__none") return "sin estado";
  if (estado === "en_progreso") return "en progreso";
  return estado;
}

function docKindLabel(kind) {
  if (kind === "generated") return "generado";
  if (kind === "orphan") return "huérfano";
  return "manual";
}

function plural(n, singular, pluralForm) {
  return `${n} ${n === 1 ? singular : pluralForm}`;
}

function norm(text) {
  return (text || "")
    .toString()
    .toLowerCase()
    .normalize("NFD")
    .replace(/[\u0300-\u036f]/g, "");
}

function el(tag, attrs = {}, ...children) {
  const node = document.createElement(tag);
  for (const [key, value] of Object.entries(attrs)) {
    if (value == null || value === false) continue;
    if (key === "class") node.className = value;
    else if (key === "text") node.textContent = value;
    else if (key.startsWith("on") && typeof value === "function") node.addEventListener(key.slice(2), value);
    else node.setAttribute(key, value === true ? "" : String(value));
  }
  for (const child of children.flat(Infinity)) {
    if (child == null || child === false) continue;
    node.append(child instanceof Node ? child : document.createTextNode(String(child)));
  }
  return node;
}
