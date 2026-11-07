import { useState } from "react";

import { Button } from "@/ui/button";

import { useEu } from "../../api/comentarios";
import {
  useApagarVisualizacao,
  useEditarVisualizacao,
  type MudancaDaVisualizacao,
  type Visualizacao,
} from "../../api/visualizacoes";
import { ErroPerto, mensagemDoErro } from "../erro-perto";

interface Props {
  vis: Visualizacao;
  link: string;
  aoApagar: () => void;
}

const BOTAO = "h-8 justify-start px-2";

// podeEditar decide o que aparece; privada, protegida e salvar sozinho são só de quem criou
export function MenuDaVisualizacao({ vis, link, aoApagar }: Props) {
  const editar = useEditarVisualizacao();
  const eu = useEu().data;
  // a Lista e o Quadro de fábrica vêm sem criadaPor: ninguém muda privada, protegida nem salvar sozinho
  const criador = eu !== undefined && vis.criadaPor?.id === eu.id;
  const mudar = (m: MudancaDaVisualizacao) => editar.mutate({ id: vis.id, ...m });
  return (
    <div className="flex flex-col gap-1">
      {vis.podeEditar && <Renomear vis={vis} aoRenomear={(nome) => mudar({ nome })} />}
      {vis.podeEditar && (
        <Button
          variante="fantasma"
          className={BOTAO}
          onClick={() => mudar({ fixada: !vis.fixada })}
        >
          {vis.fixada ? "Desafixar" : "Fixar"}
        </Button>
      )}
      {vis.podeEditar && !vis.padrao && !vis.privada && (
        <Button variante="fantasma" className={BOTAO} onClick={() => mudar({ padrao: true })}>
          Marcar como padrão
        </Button>
      )}
      {criador && <OpcoesDoCriador vis={vis} aoMudar={mudar} />}
      <CopiarLink link={link} />
      <ErroPerto texto={mensagemDoErro(editar.error)} />
      {vis.podeEditar && !vis.minhas && <Apagar vis={vis} aoApagar={aoApagar} />}
    </div>
  );
}

function Renomear({ vis, aoRenomear }: { vis: Visualizacao; aoRenomear: (n: string) => void }) {
  const [nome, setNome] = useState(vis.nome);
  const valido = nome.trim().length > 0 && nome.trim() !== vis.nome;
  return (
    <form
      className="flex gap-1 border-b pb-2"
      onSubmit={(e) => {
        e.preventDefault();
        if (valido) aoRenomear(nome.trim());
      }}
    >
      <input
        aria-label="Nome da visualização"
        maxLength={60}
        value={nome}
        onChange={(e) => setNome(e.target.value)}
        className="h-8 min-w-0 flex-1 rounded-md border border-input bg-card px-2 text-[13px]"
      />
      <Button type="submit" variante="contorno" className="h-8 px-2" disabled={!valido}>
        Renomear
      </Button>
    </form>
  );
}

function OpcoesDoCriador(p: { vis: Visualizacao; aoMudar: (m: MudancaDaVisualizacao) => void }) {
  const { vis, aoMudar } = p;
  const caixa = (rotulo: string, marcado: boolean, mudanca: MudancaDaVisualizacao) => (
    <label className="flex h-8 items-center gap-2 px-2">
      <input type="checkbox" checked={marcado} onChange={() => aoMudar(mudanca)} />
      {rotulo}
    </label>
  );
  return (
    <>
      {!vis.minhas && caixa("Privada (só eu vejo)", vis.privada, { privada: !vis.privada })}
      {caixa("Protegida (só eu mudo)", vis.protegida, { protegida: !vis.protegida })}
      {caixa("Salvar sozinho", vis.salvarSozinho, { salvarSozinho: !vis.salvarSozinho })}
    </>
  );
}

function CopiarLink({ link }: { link: string }) {
  const [estado, setEstado] = useState<"copiado" | "falhou">();
  const copiar = () =>
    navigator.clipboard.writeText(link).then(
      () => setEstado("copiado"),
      () => setEstado("falhou"),
    );
  return (
    <>
      <Button variante="fantasma" className={BOTAO} onClick={() => void copiar()}>
        {estado === "copiado" ? "Link copiado" : "Copiar link"}
      </Button>
      {estado === "falhou" && <ErroPerto texto={`Não foi possível copiar. O link é ${link}`} />}
    </>
  );
}

function Apagar({ vis, aoApagar }: { vis: Visualizacao; aoApagar: () => void }) {
  const apagar = useApagarVisualizacao();
  const [confirmar, setConfirmar] = useState(false);
  return (
    <div className="flex flex-col gap-1 border-t pt-2">
      <Button
        variante="fantasma"
        className={`${BOTAO} text-destructive`}
        disabled={apagar.isPending}
        onClick={() =>
          confirmar ? apagar.mutate(vis.id, { onSuccess: aoApagar }) : setConfirmar(true)
        }
      >
        {confirmar ? `Confirmar: apagar "${vis.nome}"` : "Apagar visualização"}
      </Button>
      <ErroPerto texto={mensagemDoErro(apagar.error)} />
    </div>
  );
}
