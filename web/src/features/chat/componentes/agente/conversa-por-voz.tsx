import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { reportarErro } from "@/api/erros-front";
import { Button } from "@/ui/button";

import { chaveMensagens } from "../../api/mensagens";
import {
  abrirSessaoDeVoz,
  encerrarVoz,
  guardarFalas,
  rodarFerramenta,
  type Uso,
} from "../../api/voz-ao-vivo";
import { Legendas, type Linha } from "./legendas-da-voz";
import { MandacaruFalante } from "./mandacaru-falante";
import { acompanharVez, chegouAVez, type Vez, vezZerada } from "./vez-de-responder";

type Estado = "conectando" | "ouvindo" | "falando" | "erro";

// doc: developers.openai.com/api/docs/guides/voice-webrtc (SDP em /v1/realtime/calls)
const URL_REALTIME = "https://api.openai.com/v1/realtime/calls";

interface Ligacao {
  pc: RTCPeerConnection;
  mic: MediaStream;
  ctx: AudioContext;
  quadro: number;
}

function mensagemDoErro(e: unknown): string {
  if (!navigator.onLine) return "Sem internet. Confira a conexão e tente de novo.";
  if (e instanceof DOMException && e.name === "NotAllowedError")
    return "O navegador bloqueou o microfone. Libere o acesso e tente de novo.";
  return "Não deu para falar com o Caco agora. Tente de novo.";
}

type Evento = {
  type: string;
  delta?: string;
  transcript?: string;
  name?: string;
  call_id?: string;
  arguments?: string;
  item_id?: string;
  audio_end_ms?: number;
  // evento "error" do servidor Realtime
  error?: { message?: string; code?: string };
  // response.done: developers.openai.com/api/reference/resources/realtime (RealtimeResponseUsage)
  response?: {
    usage?: {
      input_token_details?: {
        text_tokens?: number;
        audio_tokens?: number;
        cached_tokens_details?: { text_tokens?: number; audio_tokens?: number };
      };
      output_token_details?: { text_tokens?: number; audio_tokens?: number };
    };
  };
};

const usoZerado = (): Uso => ({
  entradaTexto: 0,
  entradaAudio: 0,
  cacheTexto: 0,
  cacheAudio: 0,
  saidaTexto: 0,
  saidaAudio: 0,
});

function somarUso(u: Uso, ev: Evento) {
  const e = ev.response?.usage?.input_token_details;
  const s = ev.response?.usage?.output_token_details;
  u.entradaTexto += e?.text_tokens ?? 0;
  u.entradaAudio += e?.audio_tokens ?? 0;
  u.cacheTexto += e?.cached_tokens_details?.text_tokens ?? 0;
  u.cacheAudio += e?.cached_tokens_details?.audio_tokens ?? 0;
  u.saidaTexto += s?.text_tokens ?? 0;
  u.saidaAudio += s?.audio_tokens ?? 0;
}

// a transcrição chega antes do áudio; a legenda anda no ritmo da fala (~15 caracteres por segundo em pt-BR)
const CARACTERES_POR_MS = 0.015;

// corta no fim da última palavra que cabe em n caracteres
function ateAPalavra(texto: string, n: number): string {
  if (n >= texto.length) return texto;
  const fim = texto.lastIndexOf(" ", n);
  return fim > 0 ? texto.slice(0, fim) : "";
}

// ferramenta que volta depois de desligar encontra o canal fechado, e send() lançaria
function enviar(dc: RTCDataChannel, ev: { type: string; item?: object }) {
  if (dc.readyState === "open") dc.send(JSON.stringify(ev));
}

async function usarFerramenta(dc: RTCDataChannel, vez: Vez, ev: Evento, nome: string) {
  vez.rodando++;
  let resultado: unknown;
  try {
    resultado = await rodarFerramenta(nome, JSON.parse(ev.arguments ?? "{}"));
  } catch {
    resultado = { erro: "a ferramenta falhou" };
  }
  vez.rodando--;
  vez.pendente = true;
  enviar(dc, {
    type: "conversation.item.create",
    item: { type: "function_call_output", call_id: ev.call_id, output: JSON.stringify(resultado) },
  });
  if (chegouAVez(vez)) enviar(dc, { type: "response.create" });
}

interface FalaDoCaco {
  item: string;
  texto: string;
  inicio: number;
  completa: boolean;
}

function useLigacao(aoTerminar: (conversaId?: string) => void) {
  const [estado, setEstado] = useState<Estado>("conectando");
  const [erro, setErro] = useState("");
  const [linhas, setLinhas] = useState<Linha[]>([]);
  const [atual, setAtual] = useState("");
  const [ouvindo, setOuvindo] = useState(false);
  const caco = useRef<FalaDoCaco>(undefined);
  const envio = useRef<Promise<void>>(Promise.resolve());
  const [mudo, setMudo] = useState(false);
  const boca = useRef<SVGGElement>(null);
  const uso = useRef<Uso>(usoZerado());
  const lig = useRef<Ligacao>(undefined);
  const conversa = useRef<string>(undefined);
  const sessao = useRef(crypto.randomUUID());
  const falas = useRef(0);

  // cada fala vai para o chat na hora em que termina (horário real), em fila para manter a ordem;
  // leva o uso acumulado desde o último envio, para o custo contar uma vez só
  function falou(linha: Linha) {
    const texto = linha.texto.trim();
    if (!texto) return;
    setLinhas((ls) => [...ls.slice(-3), { ...linha, texto }]);
    falas.current++;
    const u = uso.current;
    uso.current = usoZerado();
    envio.current = envio.current
      .then(() => guardarFalas([{ papel: linha.papel, texto }], u))
      .catch(() => undefined); // fala que não gravou não derruba a conversa
  }

  // o que já foi dito em voz alta da fala do Caco
  function dito(c: FalaDoCaco, ms = performance.now() - c.inicio): string {
    return ateAPalavra(c.texto, Math.floor(ms * CARACTERES_POR_MS));
  }

  function fecharCaco(cortadaEm?: number) {
    const c = caco.current;
    if (!c) return;
    caco.current = undefined;
    setAtual("");
    if (cortadaEm === undefined) falou({ papel: "caco", texto: c.texto });
    else {
      const t = dito(c, cortadaEm);
      falou({ papel: "caco", texto: t ? `${t}…` : "", cortada: true });
    }
  }

  // avança a legenda do Caco no ritmo do áudio; só re-renderiza quando muda
  useEffect(() => {
    const t = setInterval(() => {
      const c = caco.current;
      if (c) setAtual(dito(c));
    }, 100);
    return () => clearInterval(t);
  }, []);

  function aoEvento(dc: RTCDataChannel, vez: Vez, ev: Evento) {
    acompanharVez(vez, ev);
    if (chegouAVez(vez)) enviar(dc, { type: "response.create" });
    if (ev.type === "response.output_audio_transcript.delta") {
      let c = caco.current;
      if (!c || c.item !== ev.item_id) {
        fecharCaco();
        c = { item: ev.item_id ?? "", texto: "", inicio: performance.now(), completa: false };
        caco.current = c;
      }
      c.texto += ev.delta ?? "";
    } else if (ev.type === "response.output_audio_transcript.done") {
      const c = caco.current;
      if (!c || c.item !== ev.item_id) return;
      c.texto = ev.transcript ?? c.texto;
      c.completa = true;
    } else if (ev.type === "output_audio_buffer.stopped") {
      if (caco.current?.completa) fecharCaco();
    } else if (ev.type === "input_audio_buffer.speech_started") {
      setOuvindo(true);
      // a pessoa interrompeu: cancela a resposta e limpa o áudio não tocado, que no WebRTC também trunca o item
      // (developers.openai.com/api/docs/guides/realtime-conversations, "Push-to-talk > WebRTC and SIP")
      const c = caco.current;
      if (c && dito(c) !== c.texto) {
        if (vez.ativa) enviar(dc, { type: "response.cancel" });
        enviar(dc, { type: "output_audio_buffer.clear" });
        fecharCaco(performance.now() - c.inicio);
      }
    } else if (ev.type === "conversation.item.truncated" && caco.current?.item === ev.item_id) {
      fecharCaco(ev.audio_end_ms);
    } else if (ev.type === "error") {
      reportarErro("voz", new Error(`realtime: ${ev.error?.code ?? ""} ${ev.error?.message ?? ""}`.trim()));
    } else if (ev.type === "response.done" && ev.response?.usage) {
      somarUso(uso.current, ev);
    } else if (ev.type === "conversation.item.input_audio_transcription.completed") {
      setOuvindo(false);
      falou({ papel: "usuario", texto: ev.transcript ?? "" });
    } else if (ev.type === "conversation.item.input_audio_transcription.failed") {
      setOuvindo(false);
    } else if (ev.type === "response.function_call_arguments.done" && ev.name) {
      void usarFerramenta(dc, vez, ev, ev.name);
    }
  }

  // a boca do mandacaru abre com o volume da voz do Caco; sem re-render a cada quadro
  function medir(ctx: AudioContext, fluxo: MediaStream, l: Ligacao) {
    const an = ctx.createAnalyser();
    ctx.createMediaStreamSource(fluxo).connect(an);
    const buf = new Uint8Array(an.fftSize);
    let falando = false;
    const passo = () => {
      an.getByteTimeDomainData(buf);
      const nivel = buf.reduce((m, v) => Math.max(m, Math.abs(v - 128)), 0) / 128;
      boca.current?.style.setProperty("--abre", String(Math.min(1, nivel * 2)));
      if (nivel > 0.05 !== falando) {
        falando = !falando;
        setEstado(falando ? "falando" : "ouvindo");
      }
      l.quadro = requestAnimationFrame(passo);
    };
    passo();
  }

  async function ligar() {
    const pc = new RTCPeerConnection();
    const ctx = new AudioContext();
    const sessao = await abrirSessaoDeVoz();
    conversa.current = sessao.conversaId;
    const mic = await navigator.mediaDevices.getUserMedia({
      audio: { echoCancellation: true, noiseSuppression: true, autoGainControl: true, channelCount: 1, sampleRate: { ideal: 48000 } },
    });
    const l: Ligacao = { pc, mic, ctx, quadro: 0 };
    lig.current = l;
    const audio = new Audio();
    audio.autoplay = true;
    pc.ontrack = (e) => {
      const fluxo = new MediaStream([e.track]);
      audio.srcObject = fluxo;
      medir(ctx, fluxo, l);
    };
    mic.getAudioTracks().forEach((t) => pc.addTrack(t, mic));
    const dc = pc.createDataChannel("oai-events");
    const vez = vezZerada(); // uma por ligação: ferramenta de uma ligação antiga não mexe na nova
    dc.onmessage = (m: MessageEvent<string>) => aoEvento(dc, vez, JSON.parse(m.data) as Evento);
    dc.onopen = () => setEstado("ouvindo");
    pc.onconnectionstatechange = () => {
      if (pc.connectionState === "failed") falhar(new Error("conexão caiu"));
    };
    const oferta = await pc.createOffer();
    await pc.setLocalDescription(oferta);
    const r = await fetch(URL_REALTIME, {
      method: "POST",
      body: oferta.sdp,
      headers: { Authorization: `Bearer ${sessao.clientSecret}`, "Content-Type": "application/sdp" },
    });
    if (!r.ok) throw new Error(`realtime: status ${r.status} ${(await r.text()).slice(0, 500)}`);
    await pc.setRemoteDescription({ type: "answer", sdp: await r.text() });
  }

  function desligar() {
    const l = lig.current;
    lig.current = undefined;
    if (!l) return;
    cancelAnimationFrame(l.quadro);
    l.mic.getTracks().forEach((t) => t.stop());
    l.pc.close();
    void l.ctx.close();
  }

  function falhar(e: unknown) {
    reportarErro("voz", e);
    desligar();
    setErro(mensagemDoErro(e));
    setEstado("erro");
  }

  function comecar() {
    sessao.current = crypto.randomUUID();
    falas.current = 0;
    uso.current = usoZerado();
    caco.current = undefined;
    setErro("");
    setLinhas([]);
    setAtual("");
    setOuvindo(false);
    setEstado("conectando");
    ligar().catch(falhar);
  }

  // eslint-disable-next-line react-hooks/exhaustive-deps -- liga uma vez ao abrir e desliga ao fechar
  useEffect(() => (comecar(), desligar), []);

  function alternarMudo() {
    lig.current?.mic.getAudioTracks().forEach((t) => (t.enabled = mudo));
    setMudo(!mudo);
  }

  function encerrar() {
    desligar();
    fecharCaco(caco.current ? performance.now() - caco.current.inicio : undefined);
    const fim = envio.current.then(() => encerrarVoz(sessao.current, falas.current)).catch(() => undefined);
    aoTerminar(conversa.current);
    return fim;
  }

  const conversaAtual = () => conversa.current;

  return { conversa: conversaAtual, estado, erro, linhas, atual, ouvindo, mudo, boca, alternarMudo, encerrar, comecar };
}

const ROTULO: Record<Estado, string> = {
  conectando: "Conectando…",
  ouvindo: "Pode falar",
  falando: "O Caco está falando",
  erro: "",
};

// spec 081: conversa por voz ao vivo com o Caco; ao encerrar, as falas entram na conversa
export function ConversaPorVoz({ id, aoFechar }: { id: string; aoFechar: () => void }) {
  const qc = useQueryClient();
  const v = useLigacao(aoFechar);
  function encerrar() {
    const conversaId = v.conversa();
    void v.encerrar().finally(() => {
      void qc.invalidateQueries({ queryKey: chaveMensagens(conversaId ?? id) });
    });
  }
  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Conversa por voz com o Caco"
      className="fixed inset-0 z-50 flex flex-col items-center justify-center gap-8 bg-background p-6"
    >
      <MandacaruFalante humor={v.estado} bocaRef={v.boca} />
      <p role="status" className={v.estado === "erro" ? "text-destructive" : "text-muted-foreground"}>
        {v.estado === "erro" ? v.erro : v.mudo ? "Microfone desligado" : ROTULO[v.estado]}
      </p>
      <Legendas linhas={v.linhas} atual={v.atual} ouvindo={v.ouvindo} />
      <div className="flex gap-3">
        {v.estado === "erro" ? (
          <Button onClick={v.comecar}>Tentar de novo</Button>
        ) : (
          <Button variante="contorno" onClick={v.alternarMudo} aria-pressed={v.mudo}>
            {v.mudo ? "Ligar microfone" : "Silenciar"}
          </Button>
        )}
        <Button className="bg-destructive text-white hover:bg-destructive/90" onClick={encerrar}>
          Encerrar
        </Button>
      </div>
    </div>
  );
}
