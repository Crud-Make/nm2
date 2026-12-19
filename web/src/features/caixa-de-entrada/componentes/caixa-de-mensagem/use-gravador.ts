import {
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

// até 15 minutos; passou, para sozinho e mostra a prévia (spec 005, cenário 8)
export const LIMITE_DA_GRAVACAO_MS = 15 * 60 * 1000;

export type EstadoDoGravador =
  | { fase: "parado" }
  | { fase: "pedindo" }
  | { fase: "sem-permissao" }
  | { fase: "gravando"; inicio: number }
  | { fase: "previa"; arquivo: File; url: string };

type Fim = "enviar" | "previa" | "descartar";

interface Sessao {
  gravador: MediaRecorder;
  pedacos: Blob[];
  fim: Fim;
}

function arquivoDa({ gravador, pedacos }: Sessao): File {
  const mime = gravador.mimeType || "audio/webm";
  const extensao = mime.includes("mp4")
    ? "m4a"
    : mime.includes("ogg")
      ? "ogg"
      : "webm";
  return new File(pedacos, `audio.${extensao}`, { type: mime });
}

// o navegador grava webm (Chrome) ou mp4 (Safari); o servidor converte para nota de voz (decisão 008)
async function abrirGravador(
  aoParar: (sessao: Sessao) => void,
): Promise<Sessao> {
  const fluxo = await navigator.mediaDevices.getUserMedia({ audio: true });
  const sessao: Sessao = {
    gravador: new MediaRecorder(fluxo),
    pedacos: [],
    fim: "previa",
  };
  sessao.gravador.ondataavailable = (evento) =>
    sessao.pedacos.push(evento.data);
  sessao.gravador.onstop = () => {
    fluxo.getTracks().forEach((faixa) => faixa.stop());
    aoParar(sessao);
  };
  sessao.gravador.start();
  return sessao;
}

function useMaisRecente<T>(valor: T) {
  const ref = useRef(valor);
  useLayoutEffect(() => {
    ref.current = valor;
  });
  return ref;
}

export function useGravador(aoEnviar: (arquivo: File) => void) {
  const [estado, setEstado] = useState<EstadoDoGravador>({ fase: "parado" });
  const sessao = useRef<Sessao | null>(null);
  const enviar = useMaisRecente(aoEnviar);

  const aoParar = useCallback(
    (fim: Sessao) => {
      sessao.current = null;
      if (fim.fim === "descartar" || fim.pedacos.length === 0)
        return setEstado({ fase: "parado" });
      const arquivo = arquivoDa(fim);
      if (fim.fim === "enviar") {
        enviar.current(arquivo);
        return setEstado({ fase: "parado" });
      }
      setEstado({ fase: "previa", arquivo, url: URL.createObjectURL(arquivo) });
    },
    [enviar],
  );

  const comecar = useCallback(async () => {
    if (navigator.mediaDevices === undefined)
      return setEstado({ fase: "sem-permissao" });
    setEstado({ fase: "pedindo" });
    try {
      sessao.current = await abrirGravador(aoParar);
      setEstado({ fase: "gravando", inicio: Date.now() });
    } catch {
      setEstado({ fase: "sem-permissao" });
    }
  }, [aoParar]);

  const encerrar = useCallback((fim: Fim) => {
    const atual = sessao.current;
    if (atual === null || atual.gravador.state === "inactive") return;
    atual.fim = fim;
    atual.gravador.stop();
  }, []);

  useLimiteDaGravacao(estado, () => encerrar("previa"));
  useEffect(() => () => encerrar("descartar"), [encerrar]);
  return { estado, setEstado, comecar, encerrar, enviar: aoEnviar };
}

function useLimiteDaGravacao(estado: EstadoDoGravador, aoEstourar: () => void) {
  const inicio = estado.fase === "gravando" ? estado.inicio : undefined;
  const estourar = useMaisRecente(aoEstourar);
  useEffect(() => {
    if (inicio === undefined) return;
    const relogio = window.setTimeout(
      () => estourar.current(),
      LIMITE_DA_GRAVACAO_MS - (Date.now() - inicio),
    );
    return () => window.clearTimeout(relogio);
  }, [inicio, estourar]);
}
