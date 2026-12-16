import { useEffect, useRef, useState, useSyncExternalStore } from "react";

import type { MensagemChat } from "../../api/mensagens";
import { IconeChat } from "../icones";

const CHAVE = "chat.agente.ouvirRespostas";

export const urlDaVoz = (id: string) => `/v1/chat/mensagens/${id}/voz`;

// um só tocador na tela: tocar uma resposta para a que estiver tocando
type Estado = {
  id: string | null;
  fase: "parado" | "carregando" | "tocando" | "erro";
};
let estado: Estado = { id: null, fase: "parado" };
let audio: HTMLAudioElement | null = null;
const ouvintes = new Set<() => void>();
const mudar = (e: Estado) => {
  estado = e;
  ouvintes.forEach((f) => f());
};

export function calar() {
  audio?.pause();
  audio = null;
  if (estado.fase !== "parado") mudar({ id: null, fase: "parado" });
}

export function tocar(id: string) {
  calar();
  const a = new Audio(urlDaVoz(id));
  audio = a;
  mudar({ id, fase: "carregando" });
  a.onplaying = () => audio === a && mudar({ id, fase: "tocando" });
  a.onended = () => audio === a && calar();
  a.onerror = () => audio === a && mudar({ id, fase: "erro" });
  a.play().catch(() => audio === a && mudar({ id, fase: "erro" }));
}

const useTocador = () =>
  useSyncExternalStore(
    (f) => {
      ouvintes.add(f);
      return () => ouvintes.delete(f);
    },
    () => estado,
  );

// preferência só do navegador, nasce desligada
export function useOuvirRespostas() {
  const [ligado, setLigado] = useState(
    () => localStorage.getItem(CHAVE) === "1",
  );
  useEffect(() => () => calar(), []);
  const trocar = (v: boolean) => {
    localStorage.setItem(CHAVE, v ? "1" : "0");
    if (!v) calar();
    setLigado(v);
  };
  return { ligado, trocar };
}

// toca só a resposta nova que chega com a conversa aberta (chave ligada ou a pessoa falou por áudio); o histórico fica mudo
export function useLerRespostaNova(
  ligado: boolean,
  pronta: boolean,
  ultima?: MensagemChat,
) {
  const vista = useRef<string | null | undefined>(undefined);
  const falouPorAudio = useRef(false);
  const id = ultima?.id ?? null;
  const doAgente = ultima?.doAgente === true;
  const audioDaPessoa = !doAgente && ultima?.tipo === "audio";
  useEffect(() => {
    if (!pronta) return;
    const anterior = vista.current;
    vista.current = id;
    if (anterior === id) return;
    if (!doAgente) {
      falouPorAudio.current = audioDaPessoa;
      return;
    }
    const pediu = falouPorAudio.current;
    falouPorAudio.current = false;
    if (anterior !== undefined && id !== null && (ligado || pediu)) tocar(id);
  }, [ligado, pronta, id, doAgente, audioDaPessoa]);
}

export function BotaoOuvir({ id }: { id: string }) {
  const t = useTocador();
  const fase = t.id === id ? t.fase : "parado";
  const ativo = fase === "carregando" || fase === "tocando";
  return (
    <button
      type="button"
      onClick={() => (ativo ? calar() : tocar(id))}
      aria-label={ativo ? "Parar" : "Ouvir"}
      className="mt-1 inline-flex items-center gap-1 rounded px-1.5 py-0.5 text-xs text-muted-foreground hover:bg-muted hover:text-foreground"
    >
      <IconeChat
        nome={fase === "tocando" ? "parar" : "altoFalante"}
        classe={fase === "carregando" ? "size-3.5 animate-pulse" : "size-3.5"}
      />
      {fase === "carregando"
        ? "Carregando"
        : fase === "tocando"
          ? "Parar"
          : fase === "erro"
            ? "Não deu para tocar, tentar de novo"
            : "Ouvir"}
    </button>
  );
}

export function ChaveOuvirRespostas(p: {
  ligado: boolean;
  aoTrocar: (v: boolean) => void;
}) {
  return (
    <label className="ml-auto flex items-center gap-1.5 text-xs text-muted-foreground">
      <input
        type="checkbox"
        role="switch"
        checked={p.ligado}
        onChange={(e) => p.aoTrocar(e.target.checked)}
      />
      Responder em voz
    </label>
  );
}
