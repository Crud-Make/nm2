import { useState } from "react";

import { Button } from "@/ui/button";
import { Carregando, EstadoErro, EstadoVazio, Esqueleto } from "@/ui/estado";
import { Input } from "@/ui/input";
import { Label } from "@/ui/label";

import {
  useDesativarModelo,
  useModelos,
  useSubirModelo,
  type ModeloDePeca,
} from "../api/arquivos";
import { ESTADOS_DO_DOCUMENTO, formatarDataHora } from "../formatacao";
import { OrientacaoDoModelo } from "./orientacao-do-modelo";

const LIMITE_MODELO = 20 * 1024 * 1024;

export function ModelosDePeca() {
  const consulta = useModelos();
  return (
    <section aria-labelledby="titulo-modelos" className="space-y-3">
      <h2 id="titulo-modelos" className="text-base font-semibold">
        Modelos de peça
      </h2>
      <p className="text-sm text-muted-foreground">
        Peças antigas do escritório em .docx ou PDF. A minuta segue as seções,
        os pedidos e o fecho do modelo escolhido.
      </p>
      <NovoModelo />
      {consulta.isPending ? (
        <Carregando rotulo="Lendo os modelos">
          <Esqueleto className="h-16 w-full" />
        </Carregando>
      ) : consulta.isError ? (
        <EstadoErro
          mensagem="Não foi possível ler os modelos."
          aoTentar={() => void consulta.refetch()}
        />
      ) : consulta.data.length === 0 ? (
        <EstadoVazio titulo="Nenhum modelo enviado">
          Sem modelo, a minuta segue uma estrutura neutra.
        </EstadoVazio>
      ) : (
        <ul className="divide-y border-y">
          {consulta.data.map((m) => (
            <LinhaDoModelo key={m.id} modelo={m} />
          ))}
        </ul>
      )}
    </section>
  );
}

function useNovoModelo() {
  const subir = useSubirModelo();
  const [nome, setNome] = useState("");
  const [arquivo, setArquivo] = useState<File | null>(null);
  const [envios, setEnvios] = useState(0);
  const grande = arquivo !== null && arquivo.size > LIMITE_MODELO;
  const pode =
    nome.trim() !== "" && arquivo !== null && !grande && !subir.isPending;
  const enviar = () => {
    if (!pode) return;
    const limpar = () => {
      setNome("");
      setArquivo(null);
      setEnvios((n) => n + 1);
    };
    subir.mutate({ nome: nome.trim(), arquivo }, { onSuccess: limpar });
  };
  return { subir, nome, setNome, setArquivo, envios, grande, pode, enviar };
}

function NovoModelo() {
  const { subir, nome, setNome, setArquivo, envios, grande, pode, enviar } =
    useNovoModelo();
  return (
    <form
      className="flex flex-wrap items-end gap-3"
      onSubmit={(evento) => {
        evento.preventDefault();
        enviar();
      }}
    >
      <div className="min-w-48 flex-1 space-y-1">
        <Label htmlFor="nome-do-modelo">Nome do modelo</Label>
        <Input
          id="nome-do-modelo"
          maxLength={120}
          value={nome}
          onChange={(e) => setNome(e.target.value)}
        />
      </div>
      <CampoDoArquivo key={envios} aoEscolher={setArquivo} />
      <Button type="submit" disabled={!pode}>
        {subir.isPending ? "Enviando…" : "Subir modelo"}
      </Button>
      {grande && (
        <p className="w-full text-sm text-destructive">
          O arquivo passa de 20 MB.
        </p>
      )}
      {subir.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          Não foi possível subir o modelo. Confira se é .docx ou PDF e tente de
          novo.
        </p>
      )}
    </form>
  );
}

function LinhaDoModelo({ modelo }: { modelo: ModeloDePeca }) {
  const desativar = useDesativarModelo();
  return (
    <li className="flex flex-wrap items-center gap-x-6 gap-y-1 py-3">
      <div className="min-w-0 flex-1">
        <p className="truncate font-medium">{modelo.nome}</p>
        <p className="truncate text-sm text-muted-foreground">
          {modelo.arquivo.nomeArquivo}
          {modelo.arquivo.estado !== "pronto" &&
            ` · ${ESTADOS_DO_DOCUMENTO[modelo.arquivo.estado]}${modelo.arquivo.motivo === undefined ? "" : `: ${modelo.arquivo.motivo}`}`}
        </p>
      </div>
      <p className="text-sm text-muted-foreground tabular-nums">
        {formatarDataHora(modelo.criadoEm)}
      </p>
      <Button
        variante="fantasma"
        aria-label={`Desativar ${modelo.nome}`}
        disabled={desativar.isPending}
        onClick={() => desativar.mutate(modelo.id)}
      >
        Desativar
      </Button>
      {desativar.isError && (
        <p role="alert" className="w-full text-sm text-destructive">
          Não foi possível desativar. Tente de novo.
        </p>
      )}
      <OrientacaoDoModelo modelo={modelo} />
    </li>
  );
}

// a chave muda a cada envio certo e o campo volta vazio
function CampoDoArquivo({
  aoEscolher,
}: {
  aoEscolher: (arquivo: File | null) => void;
}) {
  return (
    <div className="space-y-1">
      <Label htmlFor="arquivo-do-modelo">
        Arquivo (.docx ou PDF, até 20 MB)
      </Label>
      <input
        id="arquivo-do-modelo"
        type="file"
        accept=".docx,.pdf,application/pdf,application/vnd.openxmlformats-officedocument.wordprocessingml.document"
        className="block text-sm"
        onChange={(e) => aoEscolher(e.target.files?.[0] ?? null)}
      />
    </div>
  );
}
