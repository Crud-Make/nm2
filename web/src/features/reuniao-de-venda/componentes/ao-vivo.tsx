import { useEffect, useRef, useState } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";

import { pedirChaveAoVivo, useGravarTranscricao } from "../api/reunioes";

const URL_SONIOX = "wss://stt-rt.soniox.com/transcribe-websocket";

interface Token {
  text: string;
  is_final: boolean;
}

interface Resposta {
  tokens?: Token[];
  finished?: boolean;
  error_code?: number;
}

interface Props {
  contatoId: string;
  reuniaoId: string;
  aoTexto: (texto: string) => void;
}

// como o NM ONE (MeetingTranscriptionModal): o navegador fala direto com o Soniox, com a chave temporária do back (decisão 030)
export function AoVivo({ contatoId, reuniaoId, aoTexto }: Props) {
  const gravar = useGravarTranscricao(contatoId, reuniaoId);
  const [estado, setEstado] = useState<"parado" | "abrindo" | "ouvindo" | "fechando">("parado");
  const [erro, setErro] = useState<string>();
  const ws = useRef<WebSocket>(null);
  const gravador = useRef<MediaRecorder>(null);
  const final = useRef("");

  const soltar = () => {
    gravador.current?.stream.getTracks().forEach((t) => t.stop());
    gravador.current = null;
  };
  useEffect(
    () => () => {
      soltar();
      ws.current?.close();
    },
    [],
  );

  const terminar = (falhou?: string) => {
    soltar();
    ws.current = null;
    setEstado("parado");
    if (falhou !== undefined) setErro(falhou);
    const texto = final.current.trim();
    if (texto !== "") gravar.mutate(texto);
  };

  const iniciar = async () => {
    setErro(undefined);
    setEstado("abrindo");
    let microfone: MediaStream;
    try {
      microfone = await navigator.mediaDevices.getUserMedia({ audio: true });
    } catch {
      setEstado("parado");
      return setErro("Sem permissão para o microfone. Libere no navegador e tente de novo.");
    }
    let chave: string;
    try {
      chave = (await pedirChaveAoVivo(reuniaoId)).chave;
    } catch (e) {
      microfone.getTracks().forEach((t) => t.stop());
      setEstado("parado");
      return setErro(
        ehStatus(e, 503)
          ? "Transcrição não configurada. Peça ao administrador para ligar o Soniox."
          : "Não foi possível conectar à transcrição. Tente de novo.",
      );
    }
    final.current = "";
    const conexao = new WebSocket(URL_SONIOX, ["soniox-api-key", chave]);
    ws.current = conexao;
    gravador.current = new MediaRecorder(microfone);
    conexao.onopen = () => {
      conexao.send(
        JSON.stringify({ model: "stt-rt-v6", audio_format: "auto", language_hints: ["pt"] }),
      );
      gravador.current?.addEventListener("dataavailable", (ev) => {
        if (conexao.readyState === WebSocket.OPEN && ev.data.size > 0) conexao.send(ev.data);
      });
      gravador.current?.start(250);
      setEstado("ouvindo");
    };
    conexao.onmessage = (ev: MessageEvent<string>) => {
      const r = JSON.parse(ev.data) as Resposta;
      if (r.error_code !== undefined) {
        setErro("A transcrição foi recusada pelo serviço. Tente de novo.");
        return conexao.close();
      }
      let provisorio = "";
      for (const t of r.tokens ?? []) {
        if (t.is_final) final.current += t.text;
        else provisorio += t.text;
      }
      aoTexto(final.current + provisorio);
      if (r.finished === true) conexao.close();
    };
    conexao.onerror = () => setErro("A conexão com a transcrição caiu.");
    conexao.onclose = () => {
      if (ws.current === conexao) terminar();
    };
  };

  const parar = () => {
    setEstado("fechando");
    gravador.current?.stop();
    soltar();
    // frame de texto vazio encerra o stream; o Soniox manda o resto e "finished" e fecha
    if (ws.current?.readyState === WebSocket.OPEN) ws.current.send("");
    else terminar();
  };

  const aviso = erro ?? (gravar.isError ? "Não foi possível gravar a transcrição." : undefined);
  return (
    <div className="flex flex-wrap items-center gap-2">
      {estado === "ouvindo" || estado === "fechando" ? (
        <Button variante="contorno" disabled={estado === "fechando"} onClick={parar}>
          {estado === "fechando" ? "Finalizando..." : "Parar transcrição"}
        </Button>
      ) : (
        <Button variante="contorno" disabled={estado === "abrindo"} onClick={() => void iniciar()}>
          {estado === "abrindo" ? "Conectando..." : "Transcrever ao vivo"}
        </Button>
      )}
      {estado === "ouvindo" && (
        <span className="text-xs text-muted-foreground">Ouvindo o microfone</span>
      )}
      {gravar.isSuccess && estado === "parado" && (
        <span className="text-xs text-muted-foreground">Transcrição gravada na reunião</span>
      )}
      {aviso !== undefined && (
        <p role="alert" className="w-full text-sm text-destructive">
          {aviso}
        </p>
      )}
    </div>
  );
}
