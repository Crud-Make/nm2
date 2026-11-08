import type { ReactNode } from "react";

import { Input } from "@/ui/input";

import { useEquipe } from "../../api/arvore";
import { useTiposDeTarefa } from "../../api/cadastros";
import type { ConfigFormulario, EscritasDoFormulario, Formulario } from "../../api/formularios";
import { useStatusDoNo } from "../../api/status";
import { ErroPerto } from "../erro-perto";
import { AparenciaDoFormulario } from "./aparencia-do-formulario";
import type { ErroLocalizado } from "./erro-do-formulario";

interface Props {
  formulario: Formulario;
  escritas: EscritasDoFormulario;
  config: ConfigFormulario;
  erro: ErroLocalizado | undefined;
  aoMudar: (config: ConfigFormulario) => void;
}

const SELETOR = "h-10 rounded-lg border border-input bg-card px-2 text-sm";

function Linha(p: { rotulo: string; erro: string | undefined; children: ReactNode }) {
  return (
    <label className="flex flex-col gap-1 text-[13px]">
      {p.rotulo}
      {p.children}
      <ErroPerto texto={p.erro} />
    </label>
  );
}

// o que a tarefa criada recebe e os textos da página pública
export function AbaConfigurar({ formulario, escritas, config, erro, aoMudar }: Props) {
  const { listaId } = formulario;
  const mudar = (m: Partial<ConfigFormulario>) => aoMudar({ ...config, ...m });
  const erroEm = (campo: keyof ConfigFormulario) =>
    erro?.config === campo ? erro.texto : undefined;
  return (
    <div className="flex max-w-xl flex-col gap-4">
      <h2 className="text-sm font-medium">A tarefa criada</h2>
      <Responsaveis config={config} erro={erroEm("responsavelIds")} aoMudar={mudar} />
      <TipoEStatus listaId={listaId} config={config} erroEm={erroEm} aoMudar={mudar} />
      <Caixa
        rotulo="Copiar todas as respostas na descrição da tarefa"
        marcado={config.respostasNaDescricao}
        aoMudar={(respostasNaDescricao) => mudar({ respostasNaDescricao })}
      />
      <h2 className="border-t pt-4 text-sm font-medium">A página</h2>
      <Textos config={config} erroEm={erroEm} aoMudar={mudar} />
      <Caixa
        rotulo="Mostrar o botão de enviar outra resposta"
        marcado={config.permitirReenviar}
        aoMudar={(permitirReenviar) => mudar({ permitirReenviar })}
      />
      <AparenciaDoFormulario
        formulario={formulario}
        config={config}
        escritas={escritas}
        aoMudar={mudar}
      />
      <ErroPerto texto={erroEm("capa") ?? erroEm("tema")} />
    </div>
  );
}

function Caixa(p: { rotulo: string; marcado: boolean; aoMudar: (v: boolean) => void }) {
  return (
    <label className="flex items-center gap-2 text-sm">
      <input type="checkbox" checked={p.marcado} onChange={(e) => p.aoMudar(e.target.checked)} />
      {p.rotulo}
    </label>
  );
}

interface ParteProps {
  config: ConfigFormulario;
  aoMudar: (m: Partial<ConfigFormulario>) => void;
}

function Responsaveis({ config, erro, aoMudar }: ParteProps & { erro: string | undefined }) {
  const equipe = useEquipe();
  const ids = config.responsavelIds;
  const trocar = (id: string) =>
    aoMudar({ responsavelIds: ids.includes(id) ? ids.filter((x) => x !== id) : [...ids, id] });
  return (
    <fieldset className="flex flex-col gap-1">
      <legend className="text-[13px]">Responsáveis</legend>
      {equipe.isPending && (
        <p className="text-[13px] text-muted-foreground">Carregando a equipe…</p>
      )}
      {equipe.isError && <ErroPerto texto="Não foi possível carregar a equipe." />}
      <div className="flex flex-wrap gap-x-4 gap-y-1">
        {equipe.data?.map((u) => (
          <label key={u.id} className="flex items-center gap-2 text-sm">
            <input type="checkbox" checked={ids.includes(u.id)} onChange={() => trocar(u.id)} />
            {u.nome}
          </label>
        ))}
      </div>
      <ErroPerto texto={erro} />
    </fieldset>
  );
}

type ErroEm = (campo: keyof ConfigFormulario) => string | undefined;

function TipoEStatus(p: ParteProps & { listaId: string; erroEm: ErroEm }) {
  const tipos = useTiposDeTarefa();
  const status = useStatusDoNo("lista", p.listaId);
  const { config, aoMudar } = p;
  return (
    <div className="flex flex-wrap gap-3">
      <Linha rotulo="Tipo" erro={p.erroEm("tipoId")}>
        <select
          className={SELETOR}
          value={config.tipoId ?? ""}
          onChange={(e) => aoMudar({ tipoId: e.target.value || undefined })}
        >
          <option value="">Sem tipo</option>
          {tipos.data?.map((t) => (
            <option key={t.id} value={t.id}>
              {t.nome}
            </option>
          ))}
        </select>
      </Linha>
      <Linha rotulo="Status" erro={p.erroEm("statusId")}>
        <select
          className={SELETOR}
          value={config.statusId ?? ""}
          onChange={(e) => aoMudar({ statusId: e.target.value || undefined })}
        >
          <option value="">O primeiro da lista</option>
          {status.data?.itens.map((s) => (
            <option key={s.id} value={s.id}>
              {s.nome}
            </option>
          ))}
        </select>
      </Linha>
    </div>
  );
}

function Textos({ config, erroEm, aoMudar }: ParteProps & { erroEm: ErroEm }) {
  return (
    <>
      <Linha rotulo="Texto do botão" erro={erroEm("textoBotao")}>
        <Input
          value={config.textoBotao}
          maxLength={40}
          onChange={(e) => aoMudar({ textoBotao: e.target.value })}
        />
      </Linha>
      <Linha rotulo="Mensagem depois do envio" erro={erroEm("mensagemFinal")}>
        <textarea
          className="min-h-16 rounded-lg border border-input bg-card px-3 py-2 text-sm"
          value={config.mensagemFinal}
          maxLength={500}
          onChange={(e) => aoMudar({ mensagemFinal: e.target.value })}
        />
      </Linha>
      <Linha
        rotulo="Redirecionar para (https://, no lugar da mensagem)"
        erro={erroEm("redirecionarPara")}
      >
        <Input
          type="url"
          placeholder="https://"
          value={config.redirecionarPara ?? ""}
          maxLength={2048}
          onChange={(e) => aoMudar({ redirecionarPara: e.target.value.trim() || undefined })}
        />
      </Linha>
    </>
  );
}
