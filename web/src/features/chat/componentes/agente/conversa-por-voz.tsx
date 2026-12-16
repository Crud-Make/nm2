import { useQueryClient } from "@tanstack/react-query";
import { useEffect, useRef, useState } from "react";

import { Button } from "@/ui/button";

import { chaveMensagens } from "../../api/mensagens";
import {
  abrirSessaoDeVoz,
  guardarFalas,
  rodarFerramenta,
  type Fala,
  type Uso,
} from "../../api/voz-ao-vivo";
import { MandacaruFalante } from "./mandacaru-falante";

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

function useLigacao(aoTerminar: (falas: Fala[], uso: Uso | undefined, conversaId?: string) => void) {
  const [estado, setEstado] = useState<Estado>("conectando");
  const [erro, setErro] = useState("");
  const [legenda, setLegenda] = useState("");
  const [mudo, setMudo] = useState(false);
  const boca = useRef<SVGGElement>(null);
  const falas = useRef<Fala[]>([]);
  const uso = useRef<Uso>(usoZerado());
  const temUso = useRef(false);
  const lig = useRef<Ligacao>(undefined);
  const conversa = useRef<string>(undefined);

  function falou(papel: Fala["papel"], texto?: string) {
    const t = texto?.trim();
    if (t) falas.current.push({ papel, texto: t });
  }

  async function aoEvento(dc: RTCDataChannel, ev: Evento) {
    if (ev.type === "response.output_audio_transcript.delta")
      setLegenda((l) => l + (ev.delta ?? ""));
    else if (ev.type === "response.created") setLegenda("");
    else if (ev.type === "response.done" && ev.response?.usage) {
      somarUso(uso.current, ev);
      temUso.current = true;
    }
    else if (ev.type === "response.output_audio_transcript.done") falou("caco", ev.transcript);
    else if (ev.type === "conversation.item.input_audio_transcription.completed") {
      falou("usuario", ev.transcript);
      setLegenda(ev.transcript ?? "");
    } else if (ev.type === "response.function_call_arguments.done" && ev.name) {
      let resultado: unknown;
      try {
        resultado = await rodarFerramenta(ev.name, JSON.parse(ev.arguments ?? "{}"));
      } catch {
        resultado = { erro: "a ferramenta falhou" };
      }
      dc.send(
        JSON.stringify({
          type: "conversation.item.create",
          item: { type: "function_call_output", call_id: ev.call_id, output: JSON.stringify(resultado) },
        }),
      );
      dc.send(JSON.stringify({ type: "response.create" }));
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
    dc.onmessage = (m: MessageEvent<string>) => void aoEvento(dc, JSON.parse(m.data) as Evento);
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
    if (!r.ok) throw new Error(`realtime: status ${r.status}`);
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
    desligar();
    setErro(mensagemDoErro(e));
    setEstado("erro");
  }

  function comecar() {
    falas.current = [];
    uso.current = usoZerado();
    temUso.current = false;
    setErro("");
    setLegenda("");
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
    aoTerminar(falas.current, temUso.current ? uso.current : undefined, conversa.current);
  }

  return { estado, erro, legenda, mudo, boca, alternarMudo, encerrar, comecar };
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
  const v = useLigacao((falas, uso, conversaId) => {
    aoFechar();
    if (falas.length === 0) return;
    void guardarFalas(falas, uso).finally(() => {
      void qc.invalidateQueries({ queryKey: chaveMensagens(conversaId ?? id) });
    });
  });
  return (
    <div
      role="dialog"
      aria-modal="true"
      aria-label="Conversa por voz com o Caco"
      className="fixed inset-0 z-50 flex flex-col items-center justify-center gap-8 bg-background/95 p-6"
    >
      <MandacaruFalante humor={v.estado} bocaRef={v.boca} />
      <p role="status" className={v.estado === "erro" ? "text-destructive" : "text-muted-foreground"}>
        {v.estado === "erro" ? v.erro : v.mudo ? "Microfone desligado" : ROTULO[v.estado]}
      </p>
      <p aria-live="polite" className="min-h-16 max-w-2xl text-center text-lg">
        {v.legenda}
      </p>
      <div className="flex gap-3">
        {v.estado === "erro" ? (
          <Button onClick={v.comecar}>Tentar de novo</Button>
        ) : (
          <Button variante="contorno" onClick={v.alternarMudo} aria-pressed={v.mudo}>
            {v.mudo ? "Ligar microfone" : "Silenciar"}
          </Button>
        )}
        <Button className="bg-destructive text-white hover:bg-destructive/90" onClick={v.encerrar}>
          Encerrar
        </Button>
      </div>
    </div>
  );
}
