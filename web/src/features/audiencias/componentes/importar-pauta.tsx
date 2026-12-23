import { useState, type FormEvent, type ReactNode } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { mensagemDoErro, useImportarPauta } from "../api/registros";
import { Campo, SELETOR } from "./campos-do-registro";

// ImportarPautaModal.tsx do NM ONE (spec 033, itens 25 e 26); a lista de sistemas é a de useProcessos
const SISTEMAS = [
  "PJe TJBA",
  "PROJUDI BA",
  "TRT5",
  "TRF1",
  "TJSE",
  "eproc",
  "e-SAJ",
  "INSS",
  "Reclame Aqui",
  "Outros Sistemas",
];

export const PAUTA_RECEBIDA =
  "Pauta recebida! Cadastre as audiências manualmente por enquanto — a leitura automática por IA ainda não está ativa.";

// Mês no fuso do navegador; toISOString é UTC e viraria o mês antes da hora.
const mesAtual = () => {
  const d = new Date();
  return `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, "0")}`;
};

function Campos({ aoEscolher }: { aoEscolher: (f: File | null) => void }) {
  return (
    <>
      <Campo id="sistema" rotulo="Sistema *">
        <select id="sistema" name="sistema" defaultValue="" className={SELETOR}>
          <option value="">Selecionar...</option>
          {SISTEMAS.map((s) => (
            <option key={s} value={s}>
              {s}
            </option>
          ))}
        </select>
      </Campo>
      <Campo id="mes" rotulo="Mês de referência">
        <Input id="mes" name="mes" type="month" defaultValue={mesAtual()} />
      </Campo>
      <Campo id="pdf" rotulo="PDF da pauta *">
        <Input
          id="pdf"
          type="file"
          accept="application/pdf"
          onChange={(e) => aoEscolher(e.target.files?.[0] ?? null)}
        />
      </Campo>
    </>
  );
}

function Fundo(p: { aoFechar: () => void; children: ReactNode }) {
  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/40 p-4"
      onKeyDown={(e) => e.key === "Escape" && p.aoFechar()}
    >
      {p.children}
    </div>
  );
}

function useEnvioDaPauta(aoEnviar: () => void) {
  const importar = useImportarPauta();
  const [falta, setFalta] = useState<string>();
  const [arquivo, setArquivo] = useState<File | null>(null);
  const enviar = (e: FormEvent<HTMLFormElement>) => {
    e.preventDefault();
    const d = new FormData(e.currentTarget);
    const sistema = d.get("sistema");
    const mes = d.get("mes");
    if (typeof sistema !== "string" || sistema === "") return setFalta("Selecione o sistema");
    if (arquivo === null) return setFalta("Anexe o PDF da pauta");
    setFalta(undefined);
    const mesReferencia = typeof mes === "string" && mes !== "" ? mes : mesAtual();
    importar.mutate({ sistema, mesReferencia, arquivo }, { onSuccess: aoEnviar });
  };
  const erro =
    falta ??
    (importar.isError
      ? mensagemDoErro(importar.error, "Não foi possível enviar a pauta. Tente de novo.")
      : undefined);
  return { enviar, erro, enviando: importar.isPending, setArquivo };
}

export function ImportarPauta(p: { aoFechar: () => void; aoEnviar: () => void }) {
  const { enviar, erro, enviando, setArquivo } = useEnvioDaPauta(p.aoEnviar);
  return (
    <Fundo aoFechar={p.aoFechar}>
      <form
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-importar-pauta"
        noValidate
        onSubmit={enviar}
        className="w-full max-w-md space-y-3 rounded-lg border bg-card p-4 shadow-flutuante"
      >
        <h2 id="titulo-importar-pauta" className="text-base font-semibold">
          Importar Pauta de Audiência
        </h2>
        <p className="rounded-md border px-3 py-2 text-xs text-muted-foreground">
          Por enquanto isso só guarda o PDF. A IA montar a lista de audiências sozinha, a partir do
          arquivo, é a próxima fase — até lá, cadastre cada audiência com o botão "Nova Audiência".
        </p>
        <Campos aoEscolher={setArquivo} />
        {erro !== undefined && (
          <p role="alert" className="text-xs text-destructive">
            {erro}
          </p>
        )}
        <div className="flex justify-end gap-2 pt-2">
          <Button variante="contorno" onClick={p.aoFechar}>
            Cancelar
          </Button>
          <Button type="submit" disabled={enviando}>
            {enviando ? "Enviando..." : "Enviar"}
          </Button>
        </div>
      </form>
    </Fundo>
  );
}
