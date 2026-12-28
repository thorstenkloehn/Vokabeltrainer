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
  el("zeilen").replaceChildren(...(karte ? zeilenVon(karte) : []).map((z, i) => {
    if (z.sprechen) return neueSprechzeile(z, i);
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
  // Das Modell schon laden, Fehler meldet erst die Aufnahme.
  if (karte?.zeilen?.some((z) => z.sprechen)) api("POST", "lauterkennung").catch(() => {});
  // Nicht stören, wenn gerade unten etwas eingegeben wird.
  if (karte && !document.activeElement?.closest("#neu, #import")) el("zeilen").querySelector("input, button").focus();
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

// Eine Zeile zum Sprechen ist richtig, wenn kein Laut falsch war.
function neueSprechzeile(z, i) {
  const zeile = neuesElement("div", "zeile");
  const ort = neueSprechstelle(() => `antwort:${i}`, ({ woerter }) => {
    zeile.dataset.gesprochen = woerter.flat().every((l) => l.note !== "falsch") ? "gut" : "falsch";
    // Ohne Lücken zum Tippen ist die Karte fertig, wenn alles gesprochen ist.
    if (!felder().length && [...el("zeilen").children].every((e) => e.dataset.gesprochen)) pruefe();
  });
  const kopf = neuesElement("div", "sprechzeile");
  kopf.append(neuesElement("span", "vorsprechen", z.antwort), ort.knopf);
  zeile.append(kopf, ort.status, ort.laute);
  return zeile;
}

function pruefe() {
  if (!aktuelle || el("pruefen").hidden) return;
  const zeilen = zeilenVon(aktuelle);
  let richtige = 0;
  let verbesserte = 0;
  [...el("zeilen").children].forEach((zeile, i) => {
    const { antwort, zusatzHtml, sprechen } = zeilen[i];
    if (sprechen) {
      if (zeile.dataset.gesprochen === "gut") richtige++;
      if (zusatzHtml) zeile.append(ausHtml("p", "zusatz", zusatzHtml));
      return;
    }
    const feld = zeile.querySelector("input");
    const richtig = vereinfache(feld.value) === vereinfache(antwort);
    if (richtig) richtige++;
    if (richtig && feld.dataset.verbessert) verbesserte++;
    feld.readOnly = true;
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

function zaehleZeilen(zeilen) {
  const gesprochen = zeilen.filter((z) => z.sprechen).length;
  const getippt = zeilen.length - gesprochen;
  return [getippt && `${getippt} Lücken`, gesprochen && `${gesprochen} zum Sprechen`]
    .filter(Boolean).join(", ");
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
    const inhalt = k.zeilen ? zaehleZeilen(k.zeilen) : k.rueckseite;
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
  if (e.key !== "Enter" || e.isComposing || e.target.tagName !== "INPUT") return;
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

const MAX_AUFNAHME = 15; // Sekunden
const PAUSE = 1; // Sekunden Stille nach dem Sprechen, dann kommt das Ergebnis
let aufnahme = null; // laufende Aufnahme
let sprechfeld = "hinweis"; // zuletzt gewählte Seite, gilt auch für die nächste Karte

// Eine Stelle zum Sprechen: Knopf, Meldung und die Laute darunter.
// feld() nennt den Text der Karte als "feld:zeile", fertig() folgt auf ein Ergebnis.
function neueSprechstelle(feld, fertig = () => {}) {
  const ort = {
    feld,
    fertig,
    knopf: neuesElement("button", "aufnehmen", "🎤 Aufnehmen"),
    status: neuesElement("p", "sprechstatus"),
    laute: neuesElement("div", "laute"),
  };
  ort.knopf.type = "button";
  ort.status.setAttribute("role", "status");
  ort.knopf.onclick = () => {
    if (aufnahme?.ort === ort) {
      aufnahme.beende();
      return;
    }
    verwerfeAufnahme();
    versuche(() => nimmAuf(ort));
  };
  return ort;
}

function leereSprechen(ort, text = "") {
  ort.status.textContent = text;
  ort.laute.replaceChildren();
}

function zeigeAufnahme(ort, laeuft) {
  ort.knopf.textContent = laeuft ? "■ Fertig" : "🎤 Aufnehmen";
  ort.knopf.setAttribute("aria-pressed", String(laeuft));
}

// Bricht eine laufende Aufnahme ab, ohne sie zu bewerten.
function verwerfeAufnahme() {
  const a = aufnahme;
  aufnahme = null;
  if (!a) return;
  a.beende();
  zeigeAufnahme(a.ort, false);
  a.ort.knopf.disabled = false;
  leereSprechen(a.ort);
}

const texte = el("sprechtext");
const auswahlstelle = neueSprechstelle(() => texte.value);
el("sprechzeile").append(auswahlstelle.knopf);
el("sprechen").append(auswahlstelle.status, auswahlstelle.laute);

// Welche Seite Englisch ist, weiß nur der Lernende. Deshalb stehen alle zur Wahl.
function zeigeSprechen(karte) {
  const luecken = zeilenVon(karte).map((z, i) => [z, i]).filter(([z]) => !z.sprechen);
  const auswahl = karte.zeilen
    ? ["hinweis", "antwort"].flatMap((feld) => luecken.map(([z, i]) =>
      new Option(feld === "hinweis" ? ausHtml("span", "", z.hinweisHtml).textContent : z.antwort, `${feld}:${i}`)))
    : [
      new Option(ausHtml("span", "", karte.vorderseiteHtml).textContent, "vorderseite:"),
      new Option(karte.rueckseite, "rueckseite:"),
    ];
  texte.replaceChildren(...auswahl);
  const wie = auswahl.find((o) => o.value.startsWith(sprechfeld + ":"));
  if (wie) wie.selected = true;
  leereSprechen(auswahlstelle);
  el("sprechen").hidden = !auswahl.length;
}

texte.onchange = () => {
  sprechfeld = texte.value.split(":")[0];
  if (aufnahme?.ort === auswahlstelle) verwerfeAufnahme();
  leereSprechen(auswahlstelle);
};

async function oeffneMikrofon() {
  try {
    // Rauschfilter verfälschen leise Laute wie th und s.
    return await navigator.mediaDevices.getUserMedia({
      audio: { channelCount: 1, echoCancellation: false, noiseSuppression: false },
    });
  } catch (e) {
    throw new Error(e.name === "NotAllowedError"
      ? "Der Browser darf das Mikrofon nicht benutzen. Erlaube es links neben der Adresse."
      : "Es wurde kein Mikrofon gefunden.");
  }
}

// Nimmt auf und bewertet schon während des Sprechens.
async function nimmAuf(ort) {
  const [feld, zeile] = ort.feld().split(":");
  const pfad = `karten/${aktuelle.id}/aussprache?feld=${feld}&zeile=${zeile}`;
  let beende;
  const ende = new Promise((fertig) => { beende = fertig; });
  const a = { ort, beende };
  const gilt = () => aufnahme === a;
  aufnahme = a;
  leereSprechen(ort, "Mikrofon wird geöffnet …");
  let strom;
  let kontext;
  try {
    strom = await oeffneMikrofon();
    kontext = new AudioContext();
    await kontext.audioWorklet.addModule("aufnahme.js");
    if (!gilt()) return;

    const bloecke = [];
    const hoere = achteAufPause(kontext.sampleRate, beende);
    const knoten = new AudioWorkletNode(kontext, "aufnahme", { numberOfOutputs: 0 });
    knoten.port.onmessage = ({ data }) => {
      bloecke.push(data);
      hoere(data);
    };
    kontext.createMediaStreamSource(strom).connect(knoten);
    zeigeAufnahme(ort, true);
    leereSprechen(ort, "Sprich jetzt …");

    let laeuft = true;
    ende.then(() => { laeuft = false; });
    // Immer nur eine Anfrage, die nächste enthält dann allen Ton bis dahin.
    while (laeuft) {
      await Promise.race([ende, new Promise((r) => setTimeout(r, 150))]);
      if (!laeuft || !hoere.gesprochen()) continue;
      try {
        const zwischen = await api("POST", pfad, await alsPCM(bloecke, kontext.sampleRate));
        if (laeuft && gilt()) zeigeLaute(ort, zwischen, true);
      } catch {
        // Am Anfang ist der Ton oft noch zu kurz. Echte Fehler meldet das Endergebnis.
      }
    }
    if (!gilt()) return;
    zeigeAufnahme(ort, false);
    ort.knopf.disabled = true;
    strom.getTracks().forEach((spur) => spur.stop());
    const ergebnis = await api("POST", pfad, await alsPCM(bloecke, kontext.sampleRate));
    if (!gilt()) return;
    zeigeLaute(ort, ergebnis, false);
    aufnahme = null;
    ort.knopf.disabled = false;
    ort.fertig(ergebnis);
  } catch (e) {
    if (!gilt()) return; // abgebrochen, das stört niemanden mehr
    verwerfeAufnahme();
    throw e;
  } finally {
    strom?.getTracks().forEach((spur) => spur.stop());
    kontext?.close();
  }
}

// Merkt, wann gesprochen wurde, und beendet die Aufnahme nach einer Pause.
// Als Stille gilt, was kaum lauter ist als der leiseste Moment bisher.
function achteAufPause(rate, beende) {
  let leisester = Infinity;
  let gesprochen = 0;
  let still = 0;
  let gesamt = 0;
  const hoere = (block) => {
    const dauer = block.length / rate;
    const laut = Math.sqrt(block.reduce((summe, x) => summe + x * x, 0) / block.length);
    if (laut > 0) leisester = Math.min(leisester, laut); // vor dem Start kommt oft reine Null
    if (laut > Math.max(0.005, 4 * leisester)) {
      gesprochen += dauer;
      still = 0;
    } else {
      still += dauer;
    }
    gesamt += dauer;
    if ((hoere.gesprochen() && still > PAUSE) || gesamt > MAX_AUFNAHME) beende();
  };
  hoere.gesprochen = () => gesprochen > 0.15;
  return hoere;
}

// Das Modell braucht 16 kHz, mono, 16 Bit. Der Browser rechnet selbst um.
async function alsPCM(bloecke, rate) {
  const laenge = bloecke.reduce((n, b) => n + b.length, 0);
  if (!laenge) throw new Error("Vom Mikrofon kommt kein Ton.");
  const kontext = new OfflineAudioContext(1, Math.ceil(laenge * 16000 / rate), 16000);
  const puffer = kontext.createBuffer(1, laenge, rate);
  let stelle = 0;
  for (const b of bloecke) {
    puffer.copyToChannel(b, 0, stelle);
    stelle += b.length;
  }
  const quelle = kontext.createBufferSource();
  quelle.buffer = puffer;
  quelle.connect(kontext.destination);
  quelle.start();
  const ton = (await kontext.startRendering()).getChannelData(0);
  const daten = new DataView(new ArrayBuffer(ton.length * 2));
  ton.forEach((x, i) => daten.setInt16(2 * i, Math.max(-1, Math.min(1, x)) * 32767, true));
  return daten.buffer;
}

// Beim Sprechen (live) sind nur gute Laute sicher, der Rest kommt vielleicht noch.
function zeigeLaute(ort, { text, woerter, gehoert }, live) {
  const alle = woerter.flat();
  const gute = alle.filter((l) => l.note === "gut").length;
  if (!live) ort.status.textContent = `„${text}“: ${gute} von ${alle.length} Lauten gut`;
  const gruppen = woerter.map((wort) => {
    const gruppe = neuesElement("span", "wort");
    gruppe.append(...wort.map(({ laut, note, gehoert: anderer }) => {
      const offen = live && note !== "gut";
      const e = neuesElement("span", "laut " + (offen ? "offen" : note), laut);
      let hinweis = "✓";
      if (note !== "gut") hinweis = anderer ? `eher ${anderer}` : "fehlt";
      if (note === "unsicher") hinweis += "?";
      e.append(neuesElement("small", "", offen ? "…" : hinweis));
      return e;
    }));
    return gruppe;
  });
  ort.laute.replaceChildren(...gruppen,
    neuesElement("p", "gehoert", "Gehört: " + (gehoert.join(" ") || "–")));
}

document.addEventListener("keydown", (e) => {
  if (e.repeat || e.ctrlKey || e.altKey || e.metaKey || e.target.closest("#neu, #import, select")) return;
  if (/^[1-4]$/.test(e.key)) bewerte(Number(e.key));
});

versuche(aktualisiere);
