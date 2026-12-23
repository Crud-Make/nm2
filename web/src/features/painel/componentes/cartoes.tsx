import { registrarCliqueNoCartao, type PainelEmpresarial } from "../api/painel";
import { dinheiroCompacto, nomeDoPeriodo, palavraDoPeriodo } from "../formatacao";
import { Cartao, Fio, Variacao } from "./pecas";

// spec 072, cenário 9: cada cartão com a sua cor
const TOM = "bg-primary/10 text-primary";
const VERDE = "bg-emerald-500/10 text-emerald-700 dark:text-emerald-400";
const VIOLETA = "bg-violet-500/10 text-violet-700 dark:text-violet-400";

function rodapeDosComprovantes(dados: PainelEmpresarial): string {
  const n = dados.comprovantes.conferidos;
  const texto = `${n} já conferido${n === 1 ? "" : "s"}`;
  if (dados.comprovantes.somaCentavos <= 0) return texto;
  return `${texto} · ${dinheiroCompacto(dados.comprovantes.somaCentavos)} somados`;
}

function rodapeDosContatos(dados: PainelEmpresarial): string {
  const base = `${dados.contatosNovos.mes} no mês`;
  if (dados.contatosNovos.semTriagem <= 0) return base;
  return `${base} · ${dados.contatosNovos.semTriagem} sem triagem`;
}

function rodapeDoAtraso(parcelas: number): string {
  if (parcelas === 0) return "Nenhuma parcela vencida";
  const palavra = parcelas === 1 ? "parcela vencida" : "parcelas vencidas";
  return `${parcelas} ${palavra}`;
}

function CartaoEntrou({ dados }: { dados: PainelEmpresarial }) {
  return (
    <Cartao
      destaque
      href="/financeiro"
      rotulo={`Entrou nesta ${palavraDoPeriodo(dados.periodo)}`}
      valor={dinheiroCompacto(dados.entrou.centavos)}
      icone="carteira"
      tom={TOM}
      variacao={<Variacao pct={dados.entrou.variacao} />}
      rodape={nomeDoPeriodo(dados.periodo, dados.inicio, dados.fim)}
      fio={<Fio dados={dados.entrou.fio} />}
      aoClicar={() => registrarCliqueNoCartao("entrou")}
    />
  );
}

function CartaoAtraso({ dados }: { dados: PainelEmpresarial }) {
  const atraso = dados.emAtraso.centavos > 0;
  return (
    <Cartao
      href="/financeiro"
      rotulo="Em atraso"
      valor={dinheiroCompacto(dados.emAtraso.centavos)}
      icone="alerta"
      tom={atraso ? "bg-destructive/10 text-destructive" : "bg-muted text-muted-foreground"}
      rodape={rodapeDoAtraso(dados.emAtraso.parcelas)}
      aoClicar={() => registrarCliqueNoCartao("em_atraso")}
    />
  );
}

export function Cartoes({ dados }: { dados: PainelEmpresarial }) {
  return (
    <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
      <CartaoEntrou dados={dados} />
      <Cartao
        href="/financeiro"
        rotulo="Comprovantes recebidos"
        valor={String(dados.comprovantes.total)}
        icone="recibo"
        tom={VERDE}
        variacao={<Variacao pct={dados.comprovantes.variacao} />}
        rodape={rodapeDosComprovantes(dados)}
        fio={<Fio dados={dados.comprovantes.fio} cor="text-emerald-600 dark:text-emerald-400" />}
        aoClicar={() => registrarCliqueNoCartao("comprovantes")}
      />
      <Cartao
        href="/funil-vendas"
        rotulo="Contatos novos"
        valor={String(dados.contatosNovos.periodo)}
        icone="pessoa"
        tom={VIOLETA}
        variacao={<Variacao pct={dados.contatosNovos.variacao} />}
        rodape={rodapeDosContatos(dados)}
        fio={<Fio dados={dados.contatosNovos.fio} cor="text-violet-600 dark:text-violet-400" />}
        aoClicar={() => registrarCliqueNoCartao("contatos_novos")}
      />
      <CartaoAtraso dados={dados} />
    </div>
  );
}
