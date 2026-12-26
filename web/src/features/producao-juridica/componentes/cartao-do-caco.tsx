import { useState, type RefObject } from "react";

import { motivoDoCaco } from "../api/caco";
import type { DocumentoProducao } from "../api/tipos";
import { AnexosDoPedido } from "./anexos-do-pedido";
import type { Categoria } from "./categorias";
import { AREAS_JURIDICAS } from "./constantes";
import { Icone, type NomeDoIcone } from "./icones";
import { EscolhaDoCliente, EscolhaDoProcesso } from "./usar-modelo";
import { MAXIMO_DO_PEDIDO, usePedidoAoCaco } from "./use-pedido-ao-caco";

interface Props {
  categoria: Categoria;
  tipoInicial?: string;
  clienteInicial?: string;
  processoInicial?: string;
  campoRef: RefObject<HTMLTextAreaElement | null>;
  aoRedigir: (doc: DocumentoProducao) => void;
}

export function CartaoDoCaco({ categoria: c, campoRef, aoRedigir, ...inicio }: Props) {
  const estado = usePedidoAoCaco({
    categoria: c.valor,
    tipo: inicio.tipoInicial ?? c.tipos[0] ?? "",
    clienteId: inicio.clienteInicial,
    processoId: inicio.processoInicial,
    aoRedigir,
  });
  const { campos, mudar } = estado;
  return (
    <section
      aria-label={c.titulo}
      className="pj-cartao grid gap-4 rounded-xl p-4 lg:grid-cols-[1fr_auto]"
    >
      <div className="min-w-0 space-y-3">
        <Titulo categoria={c} />
        <textarea
          ref={campoRef}
          aria-label="Pedido ao Caco"
          name="pedido"
          value={campos.pedido}
          maxLength={MAXIMO_DO_PEDIDO}
          onChange={(e) => mudar.setPedido(e.target.value)}
          placeholder={c.exemplo}
          rows={3}
          className="pj-campo h-[76px] min-h-[76px] w-full resize-y rounded-lg px-3 py-2 text-[13px] leading-5 outline-none placeholder:text-muted-foreground focus-visible:border-[var(--pj-azul-vivo)]"
        />
        <Opcoes categoria={c} estado={estado} />
        <Situacao estado={estado} />
      </div>
      <Vantagens />
    </section>
  );
}

function Titulo({ categoria: c }: { categoria: Categoria }) {
  return (
    <div className="flex items-center gap-3">
      {/* unslop-ignore: pedido do Thiago, spec 090 (ícone de brilho da imagem) */}
      <Icone nome="brilho" classe="size-8 shrink-0 text-[var(--pj-azul-vivo)]" />
      <div>
        <h2 className="text-base leading-tight font-semibold">{c.titulo}</h2>
        <p className="text-xs text-texto-2">{c.texto}</p>
      </div>
    </div>
  );
}

type Estado = ReturnType<typeof usePedidoAoCaco>;

const SELETOR =
  "h-8 appearance-none rounded-lg bg-transparent pr-6 pl-7 text-xs font-medium outline-none hover:bg-pairar";

function Opcoes({ categoria: c, estado }: { categoria: Categoria; estado: Estado }) {
  const { campos, mudar } = estado;
  const [vincular, setVincular] = useState(campos.clienteId !== "" || campos.processoId !== "");
  return (
    <div className="space-y-3">
      <div className="flex flex-wrap items-center gap-x-1 gap-y-2">
        <Seletores categoria={c} estado={estado} />
        <AnexosDoPedido anexos={estado.anexos} />
        <button
          type="button"
          aria-expanded={vincular}
          onClick={() => setVincular((v) => !v)}
          className="flex h-8 items-center gap-1.5 rounded-lg px-2 text-xs font-medium hover:bg-pairar"
        >
          <Icone nome="pessoas" classe="size-4" />
          Cliente ou processo
        </button>
        <BotaoGerar categoria={c} estado={estado} />
      </div>
      {vincular && (
        <div className="grid gap-4 sm:grid-cols-2">
          <EscolhaDoCliente
            id="caco-cliente"
            valor={campos.clienteId}
            aoMudar={mudar.setClienteId}
          />
          <EscolhaDoProcesso
            id="caco-processo"
            valor={campos.processoId}
            aoMudar={mudar.setProcessoId}
          />
        </div>
      )}
    </div>
  );
}

function BotaoGerar({ categoria: c, estado }: { categoria: Categoria; estado: Estado }) {
  return (
    <button
      type="button"
      onClick={estado.gerar}
      disabled={estado.redigir.isPending}
      className="pj-botao ml-auto flex h-8 items-center justify-center gap-2 rounded-lg px-3 text-sm font-medium disabled:opacity-70"
    >
      <Icone nome="brilho" classe="size-4" />
      {estado.redigir.isPending ? "Redigindo…" : c.gerar}
      <Icone nome="direita" classe="size-4" />
    </button>
  );
}

function Seletores({ categoria: c, estado }: { categoria: Categoria; estado: Estado }) {
  const { campos, mudar } = estado;
  return (
    <>
      <Seletor icone="balanca" rotulo="Área" valor={campos.area} aoMudar={mudar.setArea}>
        <option value="">Selecionar área</option>
        {AREAS_JURIDICAS.map((a) => (
          <option key={a}>{a}</option>
        ))}
      </Seletor>
      <Seletor
        icone={c.icone}
        rotulo="Tipo de documento"
        valor={campos.tipo}
        aoMudar={mudar.setTipo}
      >
        {c.tipos.map((t) => (
          <option key={t}>{t}</option>
        ))}
      </Seletor>
    </>
  );
}

interface SeletorProps {
  icone: NomeDoIcone;
  rotulo: string;
  valor: string;
  aoMudar: (v: string) => void;
  children: React.ReactNode;
}

function Seletor({ icone, rotulo, valor, aoMudar, children }: SeletorProps) {
  return (
    <span className="relative flex items-center">
      <Icone nome={icone} classe="pointer-events-none absolute left-1.5 size-4" />
      <select
        aria-label={rotulo}
        value={valor}
        onChange={(e) => aoMudar(e.target.value)}
        className={SELETOR}
      >
        {children}
      </select>
      <Icone nome="abaixo" classe="pointer-events-none absolute right-1.5 size-3.5" />
    </span>
  );
}

function Situacao({ estado }: { estado: Estado }) {
  const { redigir, aviso } = estado;
  if (redigir.isPending) {
    return (
      <p role="status" className="text-[13px] text-texto-2">
        O Caco está redigindo. Pode levar até 2 minutos; o documento abre sozinho quando ficar
        pronto.
      </p>
    );
  }
  const erro = aviso || estado.anexos.erro || (redigir.isError ? motivoDoCaco(redigir.error) : "");
  if (erro === "") return null;
  return (
    <p role="alert" className="text-[13px] text-destructive">
      {erro}
    </p>
  );
}

const VANTAGENS: { icone: NomeDoIcone; titulo: string; texto: string }[] = [
  { icone: "raio", titulo: "Redação inteligente", texto: "com jurisprudência atualizada" },
  { icone: "certo", titulo: "Modelos personalizados", texto: "para cada área" },
  { icone: "escudo", titulo: "Mais produtividade", texto: "para sua equipe" },
];

function Vantagens() {
  return (
    <ul className="pj-linha hidden flex-col justify-center gap-4 border-l pl-4 whitespace-nowrap lg:flex">
      {VANTAGENS.map((v) => (
        <li key={v.titulo} className="flex items-center gap-3">
          <span className="grid size-8 shrink-0 place-items-center rounded-lg bg-quente-suave text-quente-texto">
            <Icone nome={v.icone} classe="size-4" />
          </span>
          <span>
            <span className="block text-sm leading-5 font-medium">{v.titulo}</span>
            <span className="text-xs text-texto-2">{v.texto}</span>
          </span>
        </li>
      ))}
    </ul>
  );
}
