import { useState, type FormEvent } from "react";

import { ErroDaApi } from "@/api/erro";
import { Button } from "@/ui/button";
import { Input } from "@/ui/input";

import { useEnviarAnexo, type OrigemAnexo } from "../api/anexos";
import { tipoDoNome, useTiposDeDocumento } from "../api/tipos-de-documento";
import { SELECAO } from "./filtros-da-carteira";
import { Icone } from "./icones";
import { NomeDoDocumento } from "./nome-do-documento";

const ORIGENS: { valor: OrigemAnexo; rotulo: string }[] = [
  { valor: "upload", rotulo: "Upload manual" },
  { valor: "scanner", rotulo: "Scanner" },
  { valor: "celular", rotulo: "Celular" },
];

function mensagemDe(erro: unknown) {
  if (erro instanceof ErroDaApi && erro.status === 413)
    return "O arquivo passa de 100 MB.";
  if (erro instanceof ErroDaApi && erro.status === 415)
    return "Tipo não aceito. Envie PDF, imagem, texto, Word ou Excel.";
  return "Erro ao anexar. Tente de novo.";
}

function useEnvio(pastaId: string, aoFechar: () => void) {
  const enviar = useEnviarAnexo(pastaId);
  const tipos = useTiposDeDocumento();
  const [nome, setNome] = useState("");
  const [origem, setOrigem] = useState<OrigemAnexo>("upload");
  const [arquivo, setArquivo] = useState<File>();
  const [erro, setErro] = useState<string>();
  const aoEnviar = (evento: FormEvent<HTMLFormElement>) => {
    evento.preventDefault();
    if (arquivo === undefined) return setErro("Selecione um arquivo");
    setErro(undefined);
    const limpo = nome.trim();
    const tipo = limpo === "" ? undefined : tipoDoNome(limpo, tipos.data ?? []);
    enviar.mutate(
      { arquivo, origem, nome: limpo === "" ? undefined : limpo, tipo },
      { onSuccess: aoFechar, onError: (e) => setErro(mensagemDe(e)) },
    );
  };
  return {
    nome,
    setNome,
    origem,
    setOrigem,
    setArquivo,
    erro,
    aoEnviar,
    pendente: enviar.isPending,
  };
}

// UploadAnexoModal do NM ONE: origem, arquivo e o nome com a lista pronta (spec 074, cenário 5)
export function EnviarAnexo({
  pastaId,
  aoFechar,
}: {
  pastaId: string;
  aoFechar: () => void;
}) {
  const {
    nome,
    setNome,
    origem,
    setOrigem,
    setArquivo,
    erro,
    aoEnviar,
    pendente,
  } = useEnvio(pastaId, aoFechar);
  return (
    <div className="fixed inset-0 z-50 grid place-items-center bg-black/40 p-4">
      <form
        onKeyDown={(e) => e.key === "Escape" && aoFechar()}
        role="dialog"
        aria-modal="true"
        aria-labelledby="titulo-anexar"
        onSubmit={aoEnviar}
        className="w-full max-w-sm space-y-4 rounded-xl border bg-card p-5 shadow-lg"
      >
        <h2
          id="titulo-anexar"
          className="flex items-center gap-2 font-semibold"
        >
          <Icone nome="enviar" classe="size-5 text-primary" /> Anexar Documento
        </h2>
        <Campos origem={origem} aoTrocar={setOrigem} aoEscolher={setArquivo} />
        <div className="space-y-1.5">
          <span className="text-xs text-muted-foreground">
            Nome (vazio: o nome do arquivo)
          </span>
          <NomeDoDocumento valor={nome} aoMudar={setNome} />
        </div>
        {erro !== undefined && (
          <p role="alert" className="text-sm text-destructive">
            {erro}
          </p>
        )}
        <div className="flex justify-end gap-2 pt-2">
          <Button variante="contorno" onClick={aoFechar}>
            Cancelar
          </Button>
          <Button type="submit" disabled={pendente}>
            <Icone nome="enviar" /> {pendente ? "Anexando…" : "Anexar"}
          </Button>
        </div>
      </form>
    </div>
  );
}

function Campos(p: {
  origem: OrigemAnexo;
  aoTrocar: (o: OrigemAnexo) => void;
  aoEscolher: (a: File | undefined) => void;
}) {
  const { origem, aoTrocar } = p;
  return (
    <>
      <label className="block space-y-1.5">
        <span className="text-xs text-muted-foreground">Origem</span>
        <select
          autoFocus
          value={origem}
          onChange={(e) =>
            aoTrocar(
              ORIGENS.find((o) => o.valor === e.target.value)?.valor ??
                "upload",
            )
          }
          className={SELECAO}
        >
          {ORIGENS.map((o) => (
            <option key={o.valor} value={o.valor}>
              {o.rotulo}
            </option>
          ))}
        </select>
      </label>
      <label className="block space-y-1.5">
        <span className="text-xs text-muted-foreground">Arquivo *</span>
        <Input
          name="arquivo"
          type="file"
          onChange={(e) => p.aoEscolher(e.target.files?.[0])}
          capture={origem === "celular" ? "environment" : undefined}
          accept={origem === "celular" ? "image/*" : undefined}
        />
      </label>
    </>
  );
}
