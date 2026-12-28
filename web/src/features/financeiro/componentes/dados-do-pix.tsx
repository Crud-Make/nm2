import { useState, type FormEvent } from "react";

import { ehStatus } from "@/api/erro";
import { Button } from "@/ui/button";
import { AvisoDeFalha, EstadoErro, Esqueleto } from "@/ui/estado";

import {
  useConfigFinanceiro,
  useSalvarConfig,
  type ConfigFinanceiro,
  type CorpoDaConfig,
} from "../api/config";
import { previaDaCobranca } from "../previa-da-cobranca";
import { DadosDaChave, TextoDaCobranca, type CamposDoPix } from "./dados-do-pix-campos";
import { Janela } from "./janela";

function camposDe(c: ConfigFinanceiro): CamposDoPix {
  return {
    escritorioNome: c.escritorioNome ?? "",
    pixTipo: c.pixTipo ?? "CNPJ",
    pixChave: c.pixChave ?? "",
    pixFavorecido: c.pixFavorecido ?? "",
    pixBanco: c.pixBanco ?? "",
    modelo: c.modeloCobranca?.trim() ? c.modeloCobranca : c.modeloPadrao,
  };
}

const ouNulo = (t: string) => (t.trim() === "" ? null : t.trim());

// texto igual ao padrão grava nulo: se o padrão melhorar, o escritório ganha junto (item 22)
function corpoDe(c: CamposDoPix, padrao: string): CorpoDaConfig {
  return {
    escritorioNome: ouNulo(c.escritorioNome),
    pixTipo: c.pixTipo,
    pixChave: ouNulo(c.pixChave),
    pixFavorecido: ouNulo(c.pixFavorecido),
    pixBanco: ouNulo(c.pixBanco),
    modeloCobranca: c.modelo.trim() === padrao.trim() ? null : ouNulo(c.modelo),
  };
}

function Previa({ texto }: { texto: string }) {
  return (
    <div className="flex flex-col gap-2">
      <p className="text-xs text-muted-foreground">Como o cliente vai receber</p>
      <div className="min-h-48 rounded-lg border bg-muted/50 p-3">
        <p className="ml-auto max-w-[92%] rounded-lg bg-card px-3 py-2 text-sm leading-relaxed whitespace-pre-wrap">
          {texto}
        </p>
      </div>
      <p className="text-xs text-muted-foreground">
        Entre colchetes, o que vem da parcela na hora de cobrar.
      </p>
    </div>
  );
}

function Rodape(p: { admin: boolean; erro: unknown; salvando: boolean; aoFechar: () => void }) {
  return (
    <>
      {p.erro !== null && (
        <p role="alert" className="text-sm text-destructive">
          {ehStatus(p.erro, 403)
            ? "Só o administrador altera estes dados."
            : "Não foi possível salvar. Tente de novo."}
        </p>
      )}
      <div className="flex justify-end gap-2">
        <Button variante="contorno" onClick={p.aoFechar}>
          {p.admin ? "Cancelar" : "Fechar"}
        </Button>
        {p.admin && (
          <Button type="submit" disabled={p.salvando}>
            {p.salvando ? "Salvando…" : "Salvar"}
          </Button>
        )}
      </div>
    </>
  );
}

function Formulario({
  config,
  admin,
  aoFechar,
}: {
  config: ConfigFinanceiro;
  admin: boolean;
  aoFechar: () => void;
}) {
  const [chave] = useState(() => crypto.randomUUID());
  const [c, setC] = useState(() => camposDe(config));
  const salvar = useSalvarConfig();
  const mudar = (parte: Partial<CamposDoPix>) => setC((x) => ({ ...x, ...parte }));
  const enviar = (e: FormEvent) => {
    e.preventDefault();
    salvar.mutate({ chave, corpo: corpoDe(c, config.modeloPadrao) }, { onSuccess: aoFechar });
  };
  return (
    <form onSubmit={enviar} className="flex flex-col gap-4">
      <div className="grid gap-4 md:grid-cols-2">
        <div className="flex flex-col gap-3">
          <DadosDaChave c={c} admin={admin} mudar={mudar} />
          <TextoDaCobranca c={c} admin={admin} padrao={config.modeloPadrao} mudar={mudar} />
        </div>
        <Previa texto={previaDaCobranca(c.modelo, c)} />
      </div>
      <Rodape
        admin={admin}
        erro={salvar.isError ? salvar.error : null}
        salvando={salvar.isPending}
        aoFechar={aoFechar}
      />
    </form>
  );
}

function Conteudo({ admin, aoFechar }: { admin: boolean; aoFechar: () => void }) {
  const config = useConfigFinanceiro(true);
  if (config.isPending) return <Esqueleto className="h-64 w-full" />;
  if (config.isLoadingError) {
    return (
      <EstadoErro
        mensagem="Não deu para carregar os dados do PIX."
        aoTentar={() => void config.refetch()}
      />
    );
  }
  return (
    <>
      <AvisoDeFalha consulta={config} />
      <Formulario config={config.data} admin={admin} aoFechar={aoFechar} />
    </>
  );
}

// PIX do escritório e o texto da cobrança que o cliente lê no WhatsApp (spec 038, item 22)
export function DadosDoPix({ admin }: { admin: boolean }) {
  const [aberto, setAberto] = useState(false);
  const fechar = () => setAberto(false);
  return (
    <>
      <Button variante="contorno" className="h-8" onClick={() => setAberto(true)}>
        Dados do PIX
      </Button>
      {aberto && (
        <Janela
          titulo="Dados do PIX e mensagem de cobrança"
          idTitulo="titulo-dados-do-pix"
          largura="max-w-3xl"
          aviso={admin ? undefined : "Só o administrador altera estes dados."}
          aoFechar={fechar}
        >
          <Conteudo admin={admin} aoFechar={fechar} />
        </Janela>
      )}
    </>
  );
}
