import { useState } from "react";

import { Button } from "@/ui/button";

const CHAVE = "minutonm.semDocumentos.naoAvisarEm";

function hoje(): string {
  return new Intl.DateTimeFormat("en-CA", {
    timeZone: "America/Sao_Paulo",
  }).format(new Date());
}

// o "não avisar de novo hoje" fica só neste navegador; sem acesso ao armazenamento, sempre avisa
export function avisoSemDocumentosLigado(): boolean {
  try {
    return window.localStorage.getItem(CHAVE) !== hoje();
  } catch {
    return true;
  }
}

function silenciarHoje() {
  try {
    window.localStorage.setItem(CHAVE, hoje());
  } catch {
    // navegador sem armazenamento: avisa de novo no próximo pedido
  }
}

interface Props {
  aoContinuar: () => void;
  aoVoltar: () => void;
}

// pedir sem nenhum documento: a minuta sai genérica (spec 056, item 10)
export function ConfirmarSemDocumentos({ aoContinuar, aoVoltar }: Props) {
  const [naoAvisar, setNaoAvisar] = useState(false);
  return (
    <div
      role="alertdialog"
      aria-label="Pedir sem documentos"
      className="space-y-2 text-sm"
    >
      <p className="font-medium">
        A minuta sai genérica sem documentos. Continuar?
      </p>
      <label className="flex items-center gap-2">
        <input
          type="checkbox"
          checked={naoAvisar}
          onChange={(e) => setNaoAvisar(e.target.checked)}
        />
        Não avisar de novo hoje
      </label>
      <div className="flex gap-2">
        <Button
          onClick={() => {
            if (naoAvisar) silenciarHoje();
            aoContinuar();
          }}
        >
          Gerar sem documentos
        </Button>
        <Button variante="contorno" onClick={aoVoltar}>
          Escolher documentos
        </Button>
      </div>
    </div>
  );
}
