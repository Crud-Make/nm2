import { useState, type FormEvent, type ReactNode } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { Label } from "@/ui/label";

import { useCriarLembrete, useEquipeDoLembrete } from "../api/lembretes";

const LIMITE = 500;

function mensagemDoErro(erro: unknown): string {
  if (ehStatus(erro, 403)) return "Só o admin cria lembretes.";
  if (ehStatus(erro, 422)) return "Confira a pessoa e a mensagem (até 500 caracteres).";
  return "Não deu para criar o lembrete. Tente de novo.";
}

function Fundo({ aoFechar, children }: { aoFechar: () => void; children: ReactNode }) {
  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      onClick={(e) => e.currentTarget === e.target && aoFechar()}
      onKeyDown={(e) => e.key === "Escape" && aoFechar()}
    >
      {children}
    </div>
  );
}

function CampoPara({ para, aoMudar }: { para: string; aoMudar: (id: string) => void }) {
  const equipe = useEquipeDoLembrete();
  const setPara = aoMudar;
  return (
    <div className="space-y-1.5">
      <Label htmlFor="lembrete-para">Para</Label>
      {equipe.isError ? (
        <p role="alert" className="text-sm text-destructive">
          Não deu para carregar a equipe.{" "}
          <button type="button" className="underline" onClick={() => void equipe.refetch()}>
            Tentar de novo
          </button>
        </p>
      ) : (
        <select
          id="lembrete-para"
          value={para}
          disabled={equipe.isPending}
          onChange={(e) => setPara(e.target.value)}
          className="h-10 w-full rounded-lg border border-input bg-card px-3 text-sm"
        >
          <option value="">{equipe.isPending ? "Carregando equipe" : "Escolha a pessoa"}</option>
          {equipe.data?.map((u) => (
            <option key={u.id} value={u.id}>
              {u.nome}
            </option>
          ))}
        </select>
      )}
    </div>
  );
}

function CampoMensagem({ mensagem, aoMudar }: { mensagem: string; aoMudar: (t: string) => void }) {
  const setMensagem = aoMudar;
  return (
    <div className="space-y-1.5">
      <Label htmlFor="lembrete-mensagem">Mensagem</Label>
      <textarea
        id="lembrete-mensagem"
        value={mensagem}
        maxLength={LIMITE}
        rows={4}
        onChange={(e) => setMensagem(e.target.value)}
        className="w-full rounded-lg border border-input bg-card px-3 py-2 text-sm"
      />
      <p className="text-right text-[11px] text-muted-foreground tabular-nums">
        {mensagem.length}/{LIMITE}
      </p>
    </div>
  );
}

function Acoes(p: { pode: boolean; enviando: boolean; aoFechar: () => void }) {
  return (
    <div className="flex justify-end gap-2">
      <Button variante="fantasma" onClick={p.aoFechar}>
        Cancelar
      </Button>
      <Button type="submit" disabled={!p.pode}>
        {p.enviando ? "Criando" : "Criar lembrete"}
      </Button>
    </div>
  );
}

export function NovoLembreteDialog({ aoFechar }: { aoFechar: () => void }) {
  // Uma chave por abertura: reenviar depois de falha de rede não duplica.
  const [chave] = useState(() => crypto.randomUUID());
  const [para, setPara] = useState("");
  const [mensagem, setMensagem] = useState("");
  const criar = useCriarLembrete();
  const texto = mensagem.trim();
  const pode = para !== "" && texto.length >= 1 && texto.length <= LIMITE && !criar.isPending;

  function enviar(e: FormEvent) {
    e.preventDefault();
    if (!pode) return;
    criar.mutate({ chave, paraUsuarioId: para, mensagem: texto }, { onSuccess: aoFechar });
  }

  return (
    <Fundo aoFechar={aoFechar}>
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="novo-lembrete-titulo"
        onSubmit={enviar}
        className="w-full max-w-md space-y-4 rounded-xl border bg-card p-5"
      >
        <h2 id="novo-lembrete-titulo" className="text-base font-semibold">
          Novo lembrete
        </h2>
        <CampoPara para={para} aoMudar={setPara} />
        <CampoMensagem mensagem={mensagem} aoMudar={setMensagem} />
        {criar.isError && (
          <p role="alert" className="text-sm text-destructive">
            {mensagemDoErro(criar.error)}
          </p>
        )}
        <Acoes pode={pode} enviando={criar.isPending} aoFechar={aoFechar} />
      </form>
    </Fundo>
  );
}
