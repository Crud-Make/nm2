import { useEffect, useRef, useState } from "react";

import type { MensagemChat } from "../../api/mensagens";

const CHAVE = "chat.agente.ouvirRespostas";

export const temVoz = () =>
  typeof window !== "undefined" && "speechSynthesis" in window;
export const calar = () => temVoz() && window.speechSynthesis.cancel();

// preferência só do navegador, nasce desligada (spec 063, "Dados" e "Riscos")
export function useOuvirRespostas() {
  const [ligado, setLigado] = useState(
    () => temVoz() && localStorage.getItem(CHAVE) === "1",
  );
  useEffect(() => () => void calar(), []);
  const trocar = (v: boolean) => {
    localStorage.setItem(CHAVE, v ? "1" : "0");
    if (!v) calar();
    setLigado(v);
  };
  return { ligado, trocar };
}

// lê só a resposta do agente que chega com a conversa aberta; o histórico da abertura fica mudo
export function useLerRespostaNova(
  ligado: boolean,
  pronta: boolean,
  ultima?: MensagemChat,
) {
  const vista = useRef<string | null | undefined>(undefined);
  const id = ultima?.id ?? null;
  const texto = ultima?.doAgente === true ? ultima.texto : "";
  useEffect(() => {
    if (!pronta) return;
    const anterior = vista.current;
    vista.current = id;
    if (anterior === undefined || anterior === id || !ligado || texto === "")
      return;
    const fala = new SpeechSynthesisUtterance(texto);
    fala.lang = "pt-BR";
    window.speechSynthesis.speak(fala);
  }, [ligado, pronta, id, texto]);
}

export function ChaveOuvirRespostas(p: {
  ligado: boolean;
  aoTrocar: (v: boolean) => void;
}) {
  if (!temVoz()) return null;
  return (
    <label className="ml-auto flex items-center gap-1.5 text-xs text-muted-foreground">
      <input
        type="checkbox"
        role="switch"
        checked={p.ligado}
        onChange={(e) => p.aoTrocar(e.target.checked)}
      />
      Ouvir respostas
    </label>
  );
}
