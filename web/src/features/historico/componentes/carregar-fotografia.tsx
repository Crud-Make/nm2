import { useState, type FormEvent } from "react";

import { Button } from "@/ui/button";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import { useCarregarFotografia, type ResultadoDaCarga } from "../api/fotografias";
import { CAMPOS_VAZIOS, validarCarga, type CamposDaCarga } from "../carga";
import { numero } from "../formatacao";
import { ProblemasPorLinha } from "./problemas-por-linha";

export function CarregarFotografia({ aoCarregar }: { aoCarregar: (id: string) => void }) {
  const [campos, setCampos] = useState<CamposDaCarga>(CAMPOS_VAZIOS);
  const [erro, setErro] = useState<string>();
  const carregar = useCarregarFotografia();
  const mudar = (m: Partial<CamposDaCarga>) => setCampos((c) => ({ ...c, ...m }));
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    const v = validarCarga(campos);
    setErro(v.ok ? undefined : v.erro);
    if (!v.ok) return;
    carregar.mutate(v.carga, {
      onSuccess: (r) => r.tipo === "carregada" && aoCarregar(r.fotografia.id),
    });
  };
  return (
    <form onSubmit={enviar} className="max-w-2xl space-y-3" noValidate>
      <CamposDoArquivo campos={campos} mudar={mudar} />
      {erro !== undefined && (
        <p role="alert" className="text-sm text-destructive">
          {erro}
        </p>
      )}
      <Button type="submit" disabled={carregar.isPending}>
        {carregar.isPending ? "Conferindo o arquivo…" : "Carregar fotografia"}
      </Button>
      {carregar.isError && (
        <p role="alert" className="text-sm text-destructive">
          {carregar.error.message}
        </p>
      )}
      {carregar.data !== undefined && <Resultado r={carregar.data} />}
    </form>
  );
}

const TEXTOS: [Exclude<keyof CamposDaCarga, "arquivo">, string][] = [
  ["tamanho", "Tamanho em bytes"],
  ["md5", "MD5 esperado"],
  ["sha256", "SHA256 esperado"],
  ["drive", "ID do arquivo no Drive (opcional)"],
];

function CamposDoArquivo({
  campos,
  mudar,
}: {
  campos: CamposDaCarga;
  mudar: (m: Partial<CamposDaCarga>) => void;
}) {
  return (
    <>
      <div className="space-y-1">
        <Label htmlFor="arquivo-jsonl">Arquivo .jsonl</Label>
        <input
          id="arquivo-jsonl"
          type="file"
          accept=".jsonl,application/x-ndjson,application/jsonl"
          className="block text-sm"
          onChange={(e) => mudar({ arquivo: e.target.files?.[0] })}
        />
      </div>
      {TEXTOS.map(([chave, rotulo]) => (
        <Texto
          key={chave}
          id={chave}
          rotulo={rotulo}
          valor={campos[chave]}
          aoMudar={(v) => mudar({ [chave]: v })}
        />
      ))}
    </>
  );
}

function Resultado({ r }: { r: ResultadoDaCarga }) {
  if (r.tipo === "carregada")
    return (
      <p role="status" className="text-sm">
        {r.nova
          ? `Fotografia carregada: ${numero(r.fotografia.linhas)} linhas, ${numero(r.fotografia.idsDistintos)} IDs. Confira o relatório e valide.`
          : "Este arquivo já estava carregado (mesmo SHA256). O relatório abaixo é o da versão existente."}
      </p>
    );
  const f = r.relatorio.fotografia;
  return (
    <div role="alert" className="space-y-2">
      <p className="text-sm text-destructive">
        Fotografia rejeitada, nada foi gravado.{" "}
        {f.motivo ?? `${numero(r.relatorio.problemas.length)} problema(s) no arquivo.`}
      </p>
      <ProblemasPorLinha problemas={r.relatorio.problemas} />
    </div>
  );
}

interface PropsDoTexto {
  id: string;
  rotulo: string;
  valor: string;
  aoMudar: (v: string) => void;
}

function Texto({ id, rotulo, valor, aoMudar }: PropsDoTexto) {
  return (
    <div className="space-y-1">
      <Label htmlFor={`carga-${id}`}>{rotulo}</Label>
      <Input
        id={`carga-${id}`}
        value={valor}
        spellCheck={false}
        autoComplete="off"
        className="font-mono text-xs"
        onChange={(e) => aoMudar(e.target.value)}
      />
    </div>
  );
}
