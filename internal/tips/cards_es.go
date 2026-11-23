package tips

// cardsES es la base de fichas en castellano, indexada por el alias de Riot en
// minusculas.
//
// **Esto es una semilla, no la base completa.** El programa funciona con lo que
// haya: sin ficha no hay tip, y no mostrar nada es un estado aceptable.
//
// Al agregar una ficha, tres reglas:
//
//  1. Que diga que hacer, no que hace la habilidad.
//  2. Que sea cierto en varios parches. Un tip que depende del balance de la
//     semana envejece mal.
//  3. Que este tambien en cards_en.go, con la misma relacion. Hay un test que
//     lo verifica.
//
// El texto va en castellano correcto, con acentos y enies: estos textos
// terminan en una UI y en prompts de LLM. El que degrada a ASCII es quien
// imprime en la consola de Windows, no el dato.
var cardsES = map[string][]Threat{
	"nami": {
		{Text: "Su burbuja es lenta y se esquiva caminando de costado: es lo único que la deja matarte, lo demás es curar."},
		{On: []Relation{RelPartner, RelLane}, Text: "Su E hace que el aliado al que toca te ralentice con cada golpe: el peligro es el que tiene al lado, no ella."},
	},
	"senna": {
		{Text: "Su W inmoviliza y viaja lejísimos: si te agarra parado, atrás viene todo el daño del equipo."},
		{Text: "Su E los vuelve difíciles de ver a ella y a los que estén cerca: si desaparecen de bot, mirá el mapa antes de empujar."},
	},
	"braum": {
		{Text: "Su E intercepta los proyectiles y los destruye: con el escudo levantado, tirarle habilidades de lejos es regalarlas."},
		{On: []Relation{RelPartner, RelLane}, Text: "Sus golpes acumulan una marca y al completarse te aturden: después de dos, salí de su alcance."},
	},
	"alistar": {
		{Text: "Su combo es W y Q casi al mismo tiempo: te empuja y te lanza por el aire. Si lo tenés al lado, ya estás en rango."},
		{Text: "Su definitiva le saca todo el control de masas y le baja el daño que recibe: con eso prendido, matarlo no es la opción."},
	},
	"viego": {
		{Text: "Si mata a alguien se mete en su cuerpo y usa sus habilidades: que caiga uno de los tuyos en la pelea lo hace más fuerte."},
		{Text: "Su aturdimiento lo tiene que cargar, y cuanto más carga más lejos llega: ese tiempo de carga es tu aviso para moverte."},
	},
	"hecarim": {
		{Text: "Cuanta más velocidad tiene, más pega: si lo ves llegar lanzado, no es solo que llega rápido, también pega más fuerte."},
		{Text: "Su E lo deja atravesar unidades y empujarte: meterte entre los minions no lo frena."},
	},
	"jhin": {
		{On: []Relation{RelLane, RelPartner}, Text: "Tiene cuatro balas y después recarga: contá los disparos, porque mientras recarga no se puede defender."},
		{Text: "Su E es una trampa invisible que te frena al pisarla: no entres al pasto sin mirar, sobre todo con poca vida."},
	},
	"soraka": {
		{Text: "Su E te silencia mientras estés adentro y te inmoviliza al terminar: salí de la zona apenas la veas en el piso."},
		{Text: "Cura al equipo entero con la definitiva: para matar a alguien hay que matarla a ella primero o cortarle la curación."},
	},
	"ahri": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Su encanto es lo que la deja matarte: es un proyectil recto y lo tapa cualquier cosa en el medio. Sin eso no tiene con qué entrar."},
		{Text: "Su definitiva son tres saltos seguidos: no la persigas creyendo que se quedó sin escape."},
	},
	"yone": {
		{On: []Relation{RelLane}, Text: "Su E lo devuelve al lugar donde la activó: cuando se separa del cuerpo, la pelea se define ahí y no donde lo ves."},
		{Text: "Su definitiva lo pone detrás del último de la fila y los arrastra a todos: no caminen alineados."},
	},
	"ezreal": {
		{On: []Relation{RelLane, RelPartner}, Text: "Su Q le baja todos los enfriamientos cuando acierta: esquivarla no es solo evitar daño, es dejarlo sin salto."},
		{Text: "Tiene un salto corto casi siempre listo: para matarlo hay que cortarle la salida antes, no perseguirlo después."},
	},
	"kaisa": {
		{Text: "Las inmovilizaciones de sus aliados le cargan la pasiva: si te agarra un control, el daño que viene después es mucho peor."},
		{Text: "Su definitiva la trae encima tuyo desde lejos: estar lejos no te protege si ya te marcó."},
	},
	"lulu": {
		{Text: "Su W te convierte en un animalito y te deja sin ataques ni habilidades: si vas a entrar, contá con que te apaga unos segundos."},
		{Text: "Su definitiva le da vida al que ibas a matar y te empuja: ese objetivo aguanta más de lo que muestra la barra."},
	},
	"jax": {
		{On: []Relation{RelLane}, Text: "Su E lo hace esquivar los ataques básicos: pegarle mientras la tiene activa es regalarle el cambio de golpes."},
		{On: []Relation{RelLane, RelJungle}, Text: "Su salto necesita una unidad para llegar: lejos de los minions y sin nada en el pasto, no tiene cómo entrar."},
	},
	"aatrox": {
		{On: []Relation{RelLane}, Text: "Su W te tira de vuelta si no salís de la zona marcada: cuando te enganche, lo primero es caminar afuera."},
		{On: []Relation{RelLane}, Text: "Se cura pegándole a campeones: cambiar golpes largos con él es curarlo, y el corte de curación es lo que lo frena."},
	},
	"masteryi": {
		{Text: "Su Q lo vuelve intocable mientras viaja: guardá el aturdimiento para cuando aterrice, no para cuando salta."},
		{Text: "Su definitiva lo hace inmune a las ralentizaciones: frenarlo con lentitud no sirve, hace falta inmovilizarlo."},
	},
	"blitzcrank": {
		{On: bot, Text: "No te pares a campo abierto: su gancho es el inicio de casi todas sus muertes. Tené minions o pared entre los dos."},
		{On: bot, Text: "Si te engancha ya estás en rango de su combo completo: no pelees ese 2v2, alejate."},
	},
	"thresh": {
		{On: bot, Text: "Su gancho se esquiva de costado, pero ojo con lo que sigue: te empuja de vuelta hacia él."},
		{On: bot, Text: "Su linterna le deja salvar al ADC de un dive: no cantes la muerte hasta que esté lejos."},
	},
	"leona": {
		{On: bot, Text: "Su todo o nada arranca con el aturdimiento. Desde el nivel 2 es el momento más peligroso del carril."},
	},
	"nautilus": {
		{On: bot, Text: "Su gancho lo bloquea cualquier cosa, hasta un minion: no lo esquives, tapalo."},
	},
	"pyke": {
		{Text: "Su ultimate ejecuta: con poca vida no estás en peligro, estás muerto. Volvé antes de lo que te parece."},
		{On: bot, Text: "Es un support que camina por el río: si desaparece del carril, no está farmeando."},
	},
	"rakan": {
		{On: bot, Text: "Su inicio es a distancia y vuelve solo: aunque lo alejes, no quedó expuesto."},
	},
	"morgana": {
		{On: bot, Text: "Su escudo bloquea el próximo CC: no gastes tu habilidad clave justo contra él."},
	},
	"lux": {
		{On: bot, Text: "Si su primera habilidad te agarra, viene el combo entero: no camines en línea recta."},
	},

	"leesin": {
		{On: []Relation{RelJungle}, Text: "Puede gankear desde el nivel 3 y pasa paredes: cuidá los costados del carril temprano."},
		{On: []Relation{RelJungle}, Text: "Si su primer tiro falla pierde casi todo el combo. Moverse de costado es toda la diferencia."},
	},
	"evelynn": {
		{On: []Relation{RelJungle}, Text: "Desde el nivel 6 es invisible hasta estar encima. Ward de control y no caminar sola."},
	},
	"amumu": {
		{On: []Relation{RelJungle}, Text: "Su inicio es a distancia y lo trae hasta vos: pegado a una pared se lo hacés más fácil."},
	},
	"warwick": {
		{On: []Relation{RelJungle}, Text: "Te detecta con poca vida y corre más rápido hacia vos: con la barra baja no estás a salvo ni lejos."},
	},

	"caitlyn": {
		{On: bot, Text: "Tiene el rango más largo del carril: de frente no vas a ganar un cambio de golpes."},
		{On: bot, Text: "Cuidá dónde pisás: sobre una de sus trampas, el combo que sigue duele mucho más."},
	},
	"draven": {
		{On: bot, Text: "Es muy fuerte temprano, sobre todo en niveles 2 y 3. Jugalo seguro hasta pasar eso."},
		{On: bot, Text: "Si no junta sus hachas pierde la mitad del daño: pelealo cuando tenga que moverse mal para agarrarlas."},
	},
	"jinx": {
		{On: bot, Text: "Con una muerte cerca se acelera y no para: no pelees a su lado justo cuando acaba de matar a alguien."},
	},
	"ashe": {
		{On: bot, Text: "Su ultimate aturde desde fuera de pantalla y es el inicio de un gank: no te quedes quieto con poca vida."},
	},
	"twitch": {
		{On: bot, Text: "Se vuelve invisible para acercarse: un ward de control en el lugar obvio le arruina el plan."},
	},

	"darius": {
		{On: []Relation{RelLane}, Text: "Su sangrado se acumula: a cinco cargas el daño es brutal. Pegá y salí, no pelees largo."},
		{On: []Relation{RelLane}, Text: "Su tirón te lleva hacia él: si te agarra, ya estás en rango de todo lo que tiene."},
	},
	"garen": {
		{On: []Relation{RelLane}, Text: "Su primer golpe silencia: si te toca, no vas a poder usar nada por unos segundos."},
		{On: []Relation{RelLane}, Text: "Su ultimate ejecuta con poca vida: no te quedes en el carril pensando que no te alcanza."},
	},
	"malphite": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Desde el nivel 6 su ultimate inicia peleas sin aviso: no se agrupen en línea."},
		{On: []Relation{RelLane, RelJungle}, Text: "Su ultimate ES la pelea, no el inicio de un combo: si la esquivás o la gasta en uno solo, se queda sin nada."},
		{On: []Relation{RelLane}, Text: "Su Q le roba tu velocidad: después de comerla no escapás caminando. Peleá antes de que te la tire, o cuando esté en enfriamiento."},
	},
	"renekton": {
		{On: []Relation{RelLane}, Text: "Su aturdimiento es la W, y con la barra de furia llena pega mucho más: con furia alta no cambies golpes, esperá a que la gaste."},
		{On: []Relation{RelLane}, Text: "Entra y sale con la E, que son dos mitades: si usó la primera para entrarte, se quedó sin la de salir. Esa es tu ventana."},
	},
	"shaco": {
		{Text: "Sus cajas no te matan: te hacen huir. El miedo es lo que lo deja matarte, así que entrar sin visión y con poca vida es el error."},
		{Text: "El golpe con el que sale de invisible es crítico garantizado, y pega más por la espalda. No pelees solo ni le des la espalda."},
	},
	"ekko": {
		{Text: "Su W no aturde sola: aturde cuando él entra al círculo. Si ves la zona en el piso, salí antes de que entre, no después."},
		{Text: "Su ultimate lo vuelve intocable y lo devuelve con vida al lugar donde estaba hace unos segundos: si desaparece, no lo persigas."},
	},
	"teemo": {
		{On: []Relation{RelLane}, Text: "Su ciegue te deja sin ataques básicos: si vivís de pegar, ese es el problema y no el daño."},
		{On: []Relation{RelLane, RelLaner}, Text: "Sus hongos son invisibles: un ward de control en el carril te ahorra muertes."},
	},
	"chogath": {
		{On: []Relation{RelLane}, Text: "Su ultimate ejecuta y no lo frena un escudo: con poca vida no te acerques, aunque le ganes el 1v1."},
	},

	"zed": {
		{On: []Relation{RelLane, RelRoamer}, Text: "El nivel 6 es el salto: su ultimate más el combo mata de una. Cuidate cuando no sepas dónde está."},
	},
	"yasuo": {
		{On: []Relation{RelLane, RelLaner, RelPartner}, Text: "Su muro bloquea todo lo que vuela: no tires habilidades a distancia contra el muro."},
	},
	"veigar": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Su jaula aturde solo en el borde: si quedás adentro, salir por el lado equivocado es la muerte."},
	},
	"annie": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Cada cuatro habilidades su próximo golpe aturde: mirá ese contador antes de acercarte."},
	},
	"katarina": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Se cura con cada muerte cercana: no peleen alrededor de ella en grupo si está viva."},
	},
	"monkeyking": {
		{On: []Relation{RelLane}, Text: "Deja un clon para engañarte: si parece que se queda quieto, probablemente no sea él."},
	},
}
