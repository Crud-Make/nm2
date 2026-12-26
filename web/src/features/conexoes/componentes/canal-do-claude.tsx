import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useCriarChaveCanal } from "../api/canal";
import { BasesDoCanal } from "./bases-do-canal";
import { COLUNAS, COMPACTO } from "./cartao";
import { ChavesDoCanal } from "./chaves-do-canal";

// spec 099: o Claude envia as bases aprovadas como material interno do Caco; só admin
export function CanalDoClaude() {
  const [gerando, setGerando] = useState(false);
  const [segredo, setSegredo] = useState<string>();
  return (
    <section aria-label="Canal do Claude" className="py-2">
      <div className={COLUNAS}>
        <h2 className="text-[13px] font-semibold">Canal do Claude</h2>
        <p className="text-sm text-muted-foreground md:col-span-3">
          O Claude envia as bases aprovadas como material interno do Caco. O atendimento externo não
          vê.
        </p>
        <div className="mt-2 md:mt-0 md:justify-self-end">
          {!gerando && segredo === undefined && (
            <Button variante="contorno" className={COMPACTO} onClick={() => setGerando(true)}>
              Gerar chave
            </Button>
          )}
        </div>
      </div>
      {gerando && (
        <NovaChave
          aoCriar={(s) => {
            setSegredo(s);
            setGerando(false);
          }}
          aoCancelar={() => setGerando(false)}
        />
      )}
      {segredo !== undefined && (
        <SegredoDaChave valor={segredo} aoFechar={() => setSegredo(undefined)} />
      )}
      <div className="mt-2 space-y-3 border-t pt-3">
        <ChavesDoCanal />
        <BasesDoCanal />
      </div>
    </section>
  );
}

function NovaChave(p: { aoCriar: (segredo: string) => void; aoCancelar: () => void }) {
  const [nome, setNome] = useState("");
  const criar = useCriarChaveCanal();
  function enviar(e: FormEvent) {
    e.preventDefault();
    const limpo = nome.trim();
    if (limpo === "") return;
    criar.mutate(limpo, { onSuccess: (c) => p.aoCriar(c.segredo) });
  }
  return (
    <form onSubmit={enviar} className="mt-2 flex flex-wrap items-end gap-2">
      <label className="flex min-w-60 flex-1 flex-col gap-1 text-sm">
        Nome da chave
        <Input
          autoFocus
          value={nome}
          maxLength={80}
          placeholder="Claude do escritório"
          onChange={(e) => setNome(e.target.value)}
        />
      </label>
      <Button type="submit" disabled={criar.isPending || nome.trim() === ""}>
        {criar.isPending ? "Gerando…" : "Gerar"}
      </Button>
      <Button variante="fantasma" onClick={p.aoCancelar}>
        Cancelar
      </Button>
      {criar.isError && (
        <p role="alert" className="w-full text-sm text-atencao">
          Não foi possível gerar a chave. Tente de novo.
        </p>
      )}
    </form>
  );
}

// o segredo vive só neste estado; fechar apaga da memória
function SegredoDaChave(p: { valor: string; aoFechar: () => void }) {
  const [copiado, setCopiado] = useState(false);
  const [falhou, setFalhou] = useState(false);
  async function copiar() {
    try {
      await navigator.clipboard.writeText(p.valor);
      setCopiado(true);
      setFalhou(false);
    } catch {
      setFalhou(true);
    }
  }
  return (
    <div className="mt-2 space-y-1.5">
      <p role="status" className="text-sm text-atencao">
        Guarde agora; não aparece de novo.
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <input
          readOnly
          aria-label="Chave do canal"
          value={p.valor}
          onFocus={(e) => e.currentTarget.select()}
          className="h-8 min-w-0 flex-1 rounded-lg border border-input bg-card px-2 font-mono text-xs"
        />
        <Button variante="contorno" onClick={() => void copiar()}>
          {copiado ? "Copiada" : "Copiar chave"}
        </Button>
        <Button variante="fantasma" onClick={p.aoFechar}>
          Fechar
        </Button>
      </div>
      {falhou && (
        <p role="alert" className="text-sm text-atencao">
          O navegador não deixou copiar. Selecione o texto e copie à mão.
        </p>
      )}
    </div>
  );
}
