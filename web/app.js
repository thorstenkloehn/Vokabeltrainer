"use strict";

const el = (id) => document.getElementById(id);
let aktuelle = null;
let stapel = ""; // leer: alle Stapel
let timer;

async function api(methode, pfad, daten) {
  const roh = daten instanceof ArrayBuffer;
  const antwort = await fetch("/api/" + pfad, {
    method: methode,
    headers: daten ? { "Content-Type": roh ? "application/octet-stream" : "application/json" } : {},
    body: daten && !roh ? JSON.stringify(daten) : daten,
  });
  if (antwort.status === 204) return null;
  const inhalt = await antwort.json();
  if (!antwort.ok) throw new Error(inhalt.fehler);
  return inhalt;
}

// Führt eine Aktion aus und zeigt Fehler auf der Seite an.
async function versuche(aktion) {
  try {
    await aktion();
    el("fehler").hidden = true;
  } catch (e) {
    el("fehler").textContent = e instanceof TypeError
      ? "Der Server ist nicht erreichbar." : e.message;
    el("fehler").hidden = false;
  }
}

// Eine einfache Karte ist ein Lückentext mit einer einzigen Zeile.
function zeilenVon(karte) {
  return karte.zeilen ?? [{ hinweis: "", antwort: karte.rueckseite }];
}

function neuesElement(name, klasse, text = "") {
  const e = document.createElement(name);
  e.className = klasse;
  e.textContent = text;
  return e;
}

// Nur für die Felder mit der Endung Html: Der Server hat sie schon entschärft.
function ausHtml(name, klasse, html) {
  const e = neuesElement(name, klasse);
  e.innerHTML = html;
  return e;
}

function zeigeKarte(karte) {
  aktuelle = karte;
  el("abfrage").hidden = !karte;
  el("fertig").hidden = !!karte;
  el("noten").hidden = true;
  el("sprechen").hidden = true;
  verwerfeAufnahme();
  el("pruefen").hidden = false;
  el("ergebnis").textContent = "";
  el("titel").innerHTML = karte ? karte.vorderseiteHtml : "";
  el("zeilen").replaceChildren(...(karte ? zeilenVon(karte) : []).map((z) => {
    const zeile = neuesElement("div", "zeile");
    const label = neuesElement("label", "");
    const feld = document.createElement("input");
    feld.lang = "de";
    feld.spellcheck = false;
    feld.autocapitalize = "off";
    if (z.hinweis) label.append(ausHtml("span", "hinweis", z.hinweisHtml));
    else feld.setAttribute("aria-label", "Antwort");
    const spiegel = neuesElement("span", "spiegel");
    spiegel.setAttribute("aria-hidden", "true");
    const huelle = neuesElement("span", "feld");
    huelle.append(feld, spiegel);
    feld.oninput = (e) => zeigeEingabe(feld, z.antwort, e.isComposing);
    feld.addEventListener("compositionend", () => zeigeEingabe(feld, z.antwort, false));
    feld.onscroll = () => { spiegel.scrollLeft = feld.scrollLeft; };
    label.append(huelle);
    zeile.append(label);
    return zeile;
  }));
  // Nicht stören, wenn gerade unten etwas eingegeben wird.
  if (karte && !document.activeElement?.closest("#neu, #import")) felder()[0].focus();
}

const felder = () => [...el("zeilen").querySelectorAll("input")];

// Groß- und Kleinschreibung zählt. Überzählige Leerzeichen sind egal,
// ae, oe, ue und ss gelten als Ersatz für Umlaute und ß.
function vereinfache(text) {
  const ersatz = { ä: "ae", ö: "oe", ü: "ue", Ä: "Ae", Ö: "Oe", Ü: "Ue", ß: "ss" };
  return text.normalize("NFC").trim()
    .replace(/\s+/g, " ")
    .replace(/ ?, ?/g, ", ")
    .replace(/[äöüÄÖÜß]/g, (z) => ersatz[z]);
}

// Liefert die Stelle des ersten falschen Buchstabens oder -1.
function ersterFehler(eingabe, antwort) {
  const ziel = vereinfache(antwort);
  for (let n = 1; n <= eingabe.length; n++) {
    if (!ziel.startsWith(vereinfache(eingabe.slice(0, n)))) return n - 1;
  }
  return -1;
}

// Färbt beim Tippen alles ab dem ersten Fehler rot. Der sichtbare Text liegt
// im Spiegel über dem Feld, weil ein Eingabefeld nur eine Farbe kennt.
function zeigeEingabe(feld, antwort, komponiert) {
  const text = feld.value;
  // Während ein Akzent zusammengesetzt wird, ist das Zeichen noch unfertig.
  const ab = komponiert ? -1 : ersterFehler(text, antwort);
  const spiegel = feld.nextElementSibling;
  if (ab < 0) {
    spiegel.textContent = text;
  } else {
    spiegel.replaceChildren(text.slice(0, ab), neuesElement("span", "rot", text.slice(ab)));
    feld.dataset.verbessert = "1";
  }
  spiegel.scrollLeft = feld.scrollLeft;
  feld.setAttribute("aria-invalid", String(ab >= 0));
  const zeile = feld.closest(".zeile");
  zeile.classList.toggle("falsch", ab >= 0);
  zeile.classList.toggle("richtig", vereinfache(text) === vereinfache(antwort));
}

function pruefe() {
  if (!aktuelle || el("pruefen").hidden) return;
  const zeilen = zeilenVon(aktuelle);
  let richtige = 0;
  let verbesserte = 0;
  felder().forEach((feld, i) => {
    const { antwort, zusatzHtml } = zeilen[i];
    const richtig = vereinfache(feld.value) === vereinfache(antwort);
    if (richtig) richtige++;
    if (richtig && feld.dataset.verbessert) verbesserte++;
    feld.readOnly = true;
    const zeile = feld.closest(".zeile");
    zeile.classList.toggle("richtig", richtig);
    zeile.classList.toggle("falsch", !richtig);
    zeile.append(neuesElement("p", "loesung", richtig ? `✓ ${antwort}` : `✗ Richtig ist: ${antwort}`));
    if (zusatzHtml) zeile.append(ausHtml("p", "zusatz", zusatzHtml));
  });
  el("ergebnis").textContent = `${richtige} von ${zeilen.length} richtig`
    + (verbesserte ? `, ${verbesserte} davon verbessert` : "");
  el("pruefen").hidden = true;
  el("noten").hidden = false;
  zeigeSprechen(aktuelle);
  // Der Vorschlag hat den Fokus, Enter übernimmt ihn.
  let vorschlag = 3;
  if (richtige < zeilen.length) vorschlag = 1;
  else if (verbesserte) vorschlag = 2;
  el("noten").querySelector(`[data-note="${vorschlag}"]`).focus();
}

function zeitpunkt(karte) {
  const wann = new Date(karte.faellig);
  if (wann <= new Date()) return "jetzt fällig";
  if (karte.intervall === 0) {
    return "fällig um " + wann.toLocaleTimeString("de", { timeStyle: "short" });
  }
  return "fällig am " + wann.toLocaleDateString("de");
}

function zeigeListe(karten) {
  const faellig = karten.filter((k) => new Date(k.faellig) <= new Date()).length;
  el("status").textContent = `${faellig} fällig, ${karten.length} gesamt`;
  el("fertig").textContent = karten.length
    ? "Für jetzt ist alles gelernt."
    : "Noch keine Karten. Lege unten deine erste an.";
  el("liste").replaceChildren(...karten.map((k) => {
    const text = document.createElement("div");
    const titel = ausHtml("span", "", k.vorderseiteHtml);
    const inhalt = k.zeilen ? `${k.zeilen.length} Lücken` : k.rueckseite;
    text.append(titel, ` – ${inhalt}`);
    const info = document.createElement("small");
    info.textContent = zeitpunkt(k);
    text.append(info);

    const knopf = document.createElement("button");
    knopf.textContent = "Löschen";
    knopf.setAttribute("aria-label", `${titel.textContent} löschen`);
    knopf.onclick = () => {
      // Erster Klick fragt nach, zweiter löscht.
      if (!knopf.dataset.sicher) {
        knopf.dataset.sicher = "1";
        knopf.textContent = "Wirklich löschen?";
        return;
      }
      versuche(async () => {
        await api("DELETE", "karten/" + k.id);
        if (aktuelle?.id === k.id) aktuelle = null;
        await aktualisiere();
      });
    };
    const zeile = document.createElement("li");
    zeile.append(text, knopf);
    return zeile;
  }));

  // Zur nächsten Fälligkeit von selbst weitermachen (höchstens eine Stunde warten).
  clearTimeout(timer);
  const kommende = karten.map((k) => new Date(k.faellig) - Date.now()).filter((ms) => ms > 0);
  if (kommende.length) {
    timer = setTimeout(() => versuche(aktualisiere), Math.min(...kommende, 3600e3) + 500);
  }
}

function zeigeStapel(karten) {
  const namen = [...new Set(karten.map((k) => k.stapel).filter(Boolean))]
    .sort((a, b) => a.localeCompare(b, "de"));
  if (!namen.includes(stapel)) stapel = "";
  el("stapel").replaceChildren(new Option("Alle Stapel", ""), ...namen.map((n) => new Option(n, n)));
  el("stapel").value = stapel;
  el("wahl").hidden = !namen.length;
  el("neuTitel").textContent = stapel ? `Neue Karte in „${stapel}“` : "Neue Karte";
}

// Eine offene Karte bleibt stehen, damit nichts mitten im Lernen wechselt.
async function aktualisiere() {
  const alle = await api("GET", "karten");
  zeigeStapel(alle);
  zeigeListe(alle.filter((k) => !stapel || k.stapel === stapel));
  if (!aktuelle) zeigeKarte(await api("GET", "lernen?stapel=" + encodeURIComponent(stapel)));
}

function bewerte(note) {
  const karte = aktuelle;
  if (!karte || el("noten").hidden) return;
  el("noten").hidden = true; // verhindert doppelte Bewertung
  versuche(async () => {
    try {
      await api("POST", `karten/${karte.id}/bewertung`, { note });
    } catch (e) {
      el("noten").hidden = false;
      throw e;
    }
    aktuelle = null;
    await aktualisiere();
  });
}

el("abfrage").onsubmit = (e) => {
  e.preventDefault();
  pruefe();
};

// Enter springt ins nächste Feld und prüft erst im letzten.
el("zeilen").onkeydown = (e) => {
  if (e.key !== "Enter" || e.isComposing) return;
  e.preventDefault();
  if (e.repeat) return;
  const alle = felder();
  const naechstes = alle[alle.indexOf(e.target) + 1];
  if (naechstes) naechstes.focus();
  else pruefe();
};

// Gehaltenes Enter darf nicht gleich bewerten.
el("noten").onkeydown = (e) => {
  if (e.repeat) e.preventDefault();
};

for (const knopf of el("noten").children) {
  knopf.onclick = () => bewerte(Number(knopf.dataset.note));
}

el("neu").onsubmit = (e) => {
  e.preventDefault();
  const formular = e.target;
  versuche(async () => {
    await api("POST", "karten", { ...Object.fromEntries(new FormData(formular)), stapel });
    formular.reset();
    await aktualisiere();
    formular.elements.vorderseite.focus();
  });
};

el("stapel").onchange = () => {
  stapel = el("stapel").value;
  el("stapel").blur(); // damit Leertaste und 1–4 wieder zum Lernen gehören
  aktuelle = null;
  versuche(aktualisiere);
};

el("import").onsubmit = (e) => {
  e.preventDefault();
  const formular = e.target;
  el("importErgebnis").textContent = "";
  versuche(async () => {
    const daten = Object.fromEntries(new FormData(formular));
    const { neu, uebersprungen } = await api("POST", "import", daten);
    formular.reset();
    stapel = daten.stapel.trim();
    aktuelle = null;
    await aktualisiere();
    el("importErgebnis").textContent = `${neu} neu, ${uebersprungen} schon vorhanden`;
  });
};

// --- Aussprache ---

const MAX_AUFNAHME = 15e3; // Millisekunden
let aufnahme = null; // laufende Aufnahme
let sprechfeld = "hinweis"; // zuletzt gewählte Seite, gilt auch für die nächste Karte

// Welche Seite Englisch ist, weiß nur der Lernende. Deshalb stehen alle zur Wahl.
function zeigeSprechen(karte) {
  const auswahl = karte.zeilen
    ? ["hinweis", "antwort"].flatMap((feld) => karte.zeilen.map((z, i) =>
      new Option(feld === "hinweis" ? ausHtml("span", "", z.hinweisHtml).textContent : z.antwort, `${feld}:${i}`)))
    : [
      new Option(ausHtml("span", "", karte.vorderseiteHtml).textContent, "vorderseite:"),
      new Option(karte.rueckseite, "rueckseite:"),
    ];
  el("sprechtext").replaceChildren(...auswahl);
  const wie = auswahl.find((o) => o.value.startsWith(sprechfeld + ":"));
  if (wie) wie.selected = true;
  leereSprechen();
  el("sprechen").hidden = false;
}

function leereSprechen(text = "") {
  el("sprechstatus").textContent = text;
  el("laute").replaceChildren();
}

function zeigeAufnahme(laeuft) {
  el("aufnehmen").textContent = laeuft ? "■ Fertig" : "🎤 Aufnehmen";
  el("aufnehmen").setAttribute("aria-pressed", String(laeuft));
  el("sprechtext").disabled = laeuft;
}

// Bricht eine laufende Aufnahme ab, ohne sie zu bewerten.
function verwerfeAufnahme() {
  const a = aufnahme;
  aufnahme = null;
  if (a) a.beende();
  zeigeAufnahme(false);
}

async function nimmAuf() {
  const karte = aktuelle;
  const a = { beende() {} };
  aufnahme = a;
  leereSprechen("Mikrofon wird geöffnet …");
  let strom;
  try {
    // Rauschfilter verfälschen leise Laute wie th und s.
    strom = await navigator.mediaDevices.getUserMedia({
      audio: { channelCount: 1, echoCancellation: false, noiseSuppression: false },
    });
  } catch (e) {
    if (aufnahme === a) verwerfeAufnahme();
    leereSprechen();
    throw new Error(e.name === "NotAllowedError"
      ? "Der Browser darf das Mikrofon nicht benutzen. Erlaube es links neben der Adresse."
      : "Es wurde kein Mikrofon gefunden.");
  }
  if (aufnahme !== a) { // inzwischen abgebrochen
    strom.getTracks().forEach((spur) => spur.stop());
    return;
  }
  const rekorder = new MediaRecorder(strom, { audioBitsPerSecond: 128000 });
  const teile = [];
  rekorder.ondataavailable = (e) => teile.push(e.data);
  const ende = new Promise((fertig) => { rekorder.onstop = fertig; });
  const uhr = setTimeout(() => a.beende(), MAX_AUFNAHME);
  a.beende = () => {
    clearTimeout(uhr);
    if (rekorder.state !== "inactive") rekorder.stop();
  };
  rekorder.start();
  zeigeAufnahme(true);
  leereSprechen("Sprich jetzt. Klicke danach auf „Fertig“.");

  await ende;
  strom.getTracks().forEach((spur) => spur.stop());
  if (aufnahme !== a) return;
  zeigeAufnahme(false);
  el("aufnehmen").disabled = true;
  leereSprechen("Wird bewertet …");
  try {
    const ton = await alsPCM(new Blob(teile));
    const [feld, zeile] = el("sprechtext").value.split(":");
    const ergebnis = await api("POST", `karten/${karte.id}/aussprache?feld=${feld}&zeile=${zeile}`, ton);
    if (aufnahme === a) zeigeLaute(ergebnis);
  } catch (e) {
    if (aufnahme === a) leereSprechen();
    throw e;
  } finally {
    el("aufnehmen").disabled = false;
    if (aufnahme === a) aufnahme = null;
  }
}

// Das Modell braucht 16 kHz, mono, 16 Bit. Der Browser rechnet selbst um.
async function alsPCM(blob) {
  const kontext = new OfflineAudioContext(1, 1, 16000);
  const ton = await kontext.decodeAudioData(await blob.arrayBuffer()).then(
    (t) => t.getChannelData(0),
    () => { throw new Error("Die Aufnahme ist zu kurz oder beschädigt."); },
  );
  const daten = new DataView(new ArrayBuffer(ton.length * 2));
  ton.forEach((x, i) => daten.setInt16(2 * i, Math.max(-1, Math.min(1, x)) * 32767, true));
  return daten.buffer;
}

function zeigeLaute({ text, woerter }) {
  const alle = woerter.flat();
  const gute = alle.filter((l) => l.note === "gut").length;
  el("sprechstatus").textContent = `„${text}“: ${gute} von ${alle.length} Lauten gut`;
  el("laute").replaceChildren(...woerter.map((wort) => {
    const gruppe = neuesElement("span", "wort");
    gruppe.append(...wort.map(({ laut, note, gehoert }) => {
      const e = neuesElement("span", "laut " + note, laut);
      let hinweis = "✓";
      if (note !== "gut") hinweis = gehoert ? `eher ${gehoert}` : "fehlt";
      if (note === "unsicher") hinweis += "?";
      e.append(neuesElement("small", "", hinweis));
      return e;
    }));
    return gruppe;
  }));
}

el("aufnehmen").onclick = () => {
  if (aufnahme) aufnahme.beende();
  else versuche(nimmAuf);
};

el("sprechtext").onchange = () => {
  sprechfeld = el("sprechtext").value.split(":")[0];
  verwerfeAufnahme();
  leereSprechen();
};

document.addEventListener("keydown", (e) => {
  if (e.repeat || e.ctrlKey || e.altKey || e.metaKey || e.target.closest("#neu, #import, select")) return;
  if (/^[1-4]$/.test(e.key)) bewerte(Number(e.key));
});

versuche(aktualisiere);
