import { useState, type ReactNode } from "react";

import { Icone } from "./icones";

// o Caco dentro da controladoria (spec 077, 4b): a logo abre o chat num painel lateral
export function BotaoDoCaco({ chat }: { chat: ReactNode }) {
  const [aberto, setAberto] = useState(false);
  return (
    <>
      <button
        type="button"
        aria-label="Abrir o Caco"
        aria-expanded={aberto}
        onClick={() => setAberto(true)}
        className="h-8 rounded-md border bg-white px-2 hover:shadow-sm"
      >
        <img src="/caco.webp" alt="" className="h-4 w-auto" />
      </button>
      {aberto && (
        <div
          className="fixed inset-0 z-40 flex justify-end bg-black/40"
          onClick={() => setAberto(false)}
        >
          <div
            role="dialog"
            aria-modal="true"
            aria-label="Caco"
            onClick={(e) => e.stopPropagation()}
            onKeyDown={(e) => e.key === "Escape" && setAberto(false)}
            className="flex h-full w-full max-w-xl flex-col border-l bg-background shadow-lg"
          >
            <div className="flex justify-end border-b px-2 py-1.5">
              <button
                type="button"
                autoFocus
                aria-label="Fechar o Caco"
                onClick={() => setAberto(false)}
                className="grid size-8 place-items-center rounded-lg hover:bg-pairar"
              >
                <Icone nome="fechar" />
              </button>
            </div>
            <div className="min-h-0 flex-1">{chat}</div>
          </div>
        </div>
      )}
    </>
  );
}
