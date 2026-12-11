import type { Editor } from "@tiptap/react";
import { useEffect, useState } from "react";

// 066-H: voz do próprio navegador (Web Speech), como o "Ouvir respostas" da 063; o back não tem TTS
const temVoz = () => typeof window !== "undefined" && "speechSynthesis" in window;
const VELOCIDADES = [0.75, 1, 1.25, 1.5, 2];

type Estado = "parado" | "tocando" | "pausado";

export function OuvirMinuta({ editor }: { editor: Editor }) {
  const [estado, setEstado] = useState<Estado>("parado");
  const [velocidade, setVelocidade] = useState(1);
  useEffect(() => () => window.speechSynthesis?.cancel(), []);
  if (!temVoz()) return null;
  const voz = window.speechSynthesis;

  const tocar = () => {
    if (estado === "pausado") {
      voz.resume();
      setEstado("tocando");
      return;
    }
    const { from, to, empty } = editor.state.selection;
    const texto = empty
      ? editor.getText({ blockSeparator: "\n" })
      : editor.state.doc.textBetween(from, to, "\n");
    if (texto.trim() === "") return;
    voz.cancel();
    const fala = new SpeechSynthesisUtterance(texto);
    fala.lang = "pt-BR";
    fala.rate = velocidade;
    fala.onend = () => setEstado("parado");
    fala.onerror = () => setEstado("parado");
    voz.speak(fala);
    setEstado("tocando");
  };
  const pausar = () => {
    voz.pause();
    setEstado("pausado");
  };
  const parar = () => {
    voz.cancel();
    setEstado("parado");
  };

  const classe = "h-8 rounded-md px-2 text-sm text-texto-2 hover:bg-pairar disabled:opacity-40";
  return (
    <div role="group" aria-label="Ouvir" className="flex items-center gap-0.5">
      {estado === "tocando" ? (
        <button type="button" className={classe} onClick={pausar}>
          Pausar
        </button>
      ) : (
        <button
          type="button"
          className={classe}
          title="Ouve a minuta inteira, ou só o trecho selecionado"
          onClick={tocar}
        >
          {estado === "pausado" ? "Continuar" : "Ouvir"}
        </button>
      )}
      <button type="button" className={classe} disabled={estado === "parado"} onClick={parar}>
        Parar
      </button>
      <select
        aria-label="Velocidade da leitura"
        className="h-8 rounded-md bg-transparent px-1 text-sm text-texto-2"
        value={velocidade}
        disabled={estado !== "parado"}
        onChange={(e) => setVelocidade(Number(e.target.value))}
      >
        {VELOCIDADES.map((v) => (
          <option key={v} value={v}>
            {v}x
          </option>
        ))}
      </select>
    </div>
  );
}
