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

	// Mid: los que te matan de una sin que entiendas de dónde salió.
	"fizz": {
		{Text: "Su E lo deja colgado de la lanza y ahí no se lo puede tocar: lo que le tires en ese momento se pierde. Esperá a que baje."},
		{Text: "Su ultimate es un pez que se te pega y después sale el tiburón: cuando te marca, moverte no alcanza, hay que alejarse de los tuyos."},
	},
	"akali": {
		{Text: "Dentro de su humo no se la puede seleccionar: lo dirigido no le entra, lo de área sí. Tirá al humo, no a ella."},
		{Text: "Su ultimate son dos saltos: el primero solo empuja, el segundo es el que ejecuta. Si sobreviviste al primero, todavía falta el peor."},
	},
	"talon": {
		{Text: "Su E salta paredes: no hay escape por el río ni por el pasto, y vuelve por el lado que no estás mirando."},
		{On: []Relation{RelLane, RelRoamer}, Text: "A la tercera habilidad suya el siguiente golpe te desangra, y ese es el daño grande: contá hasta dos y salí."},
	},
	"syndra": {
		{Text: "Su E aturde solo si hay una esfera en el medio: fijate dónde quedaron en el piso y pasá lejos de ahí."},
		{Text: "Su ultimate te tira todas las esferas juntas: cuantas más haya puestas, más duele. Con el piso lleno, no le cambies golpes."},
	},
	"orianna": {
		{Text: "La pelota no está siempre con ella: todo su daño sale de donde quedó la pelota, así que mirá la pelota y no a Orianna."},
		{Text: "Su ultimate arrastra a todos hacia la pelota: si se la pegó al que entra primero, el que termina agrupado sos vos."},
	},
	"sylas": {
		{Text: "Su ultimate le roba la definitiva de uno de ustedes: la mejor ultimate de tu equipo también es suya, contá con eso antes de pelear."},
		{Text: "Su W lo cura cada vez que pega: alargar la pelea lo deja más sano que al principio, no más débil."},
	},
	"twistedfate": {
		{On: []Relation{RelLane, RelRoamer}, Text: "Su W son tres cartas y la amarilla aturde: el color se ve antes del golpe, así sabés si acercarte o no."},
		{Text: "Desde el nivel 6 su ultimate los revela a todos y lo teletransporta: cuando lo pierdas del mapa, el que muere es el que anda solo."},
	},
	"malzahar": {
		{Text: "Su ultimate te suprime: no te podés mover, ni usar objetos, ni destello. Solo se corta con limpieza o matándolo a él."},
		{Text: "Su pasiva es un escudo que lo hace inmune al control si no recibió daño hace poco: engancharlo de entrada no funciona, primero hay que romperlo."},
	},

	// Jungla: los que aparecen cuando no los estás mirando.
	"khazix": {
		{Text: "Pega mucho más fuerte contra el que está aislado: andar separado de los tuyos es lo que lo invita, no la poca vida."},
		{Text: "Su definitiva lo vuelve invisible varias veces en la misma pelea, no una: un ward de control vale más que un objeto de daño."},
	},
	"vi": {
		{Text: "Su Q se carga antes de salir y cuanto más la carga, más lejos llega: ese momento de carga es tu aviso, y cualquier minion en el medio la frena."},
		{Text: "Su definitiva no se esquiva ni se bloquea: te sigue hasta alcanzarte. Lo único que sirve es no estar a su alcance cuando la tira."},
	},
	"nocturne": {
		{Text: "Su E te aterroriza si no te alejás antes de que termine: apenas te la pega, lo primero es correr, no pelear."},
		{Text: "Su definitiva les apaga la pantalla a todos y después salta sobre uno: cuando se oscurece, juntate con los tuyos antes de que caiga."},
	},
	"rengar": {
		{Text: "Desde el pasto te salta encima con el ataque básico: cualquier maleza sin ward de su lado del mapa es una emboscada esperándote."},
		{Text: "Su definitiva lo camufla y te marca a vos: si ves el aviso de que te está cazando, dejá de andar solo hasta que se le acabe."},
	},
	"kayn": {
		{Text: "Su E lo deja caminar por adentro de las paredes: no hay ruta de escape segura, y el gank entra por donde no hay entrada."},
		{Text: "Su definitiva lo mete adentro tuyo y lo vuelve intocable unos segundos: ese tiempo es para que llegue ayuda, porque al salir pega todo junto."},
	},
	"graves": {
		{Text: "Tiene munición limitada y recarga entre tanda y tanda: el momento de entrarle es cuando lo ves recargando, no cuando te dispara."},
		{Text: "Su humo te deja sin visión adentro: si quedás en la nube, no lo ves aunque esté al lado. Salí de la nube antes de pelear."},
	},
	"jarvaniv": {
		{Text: "Su combo es la bandera y después la Q: si ves la bandera en el piso, lo que viene es él volando hasta ahí. Alejate de la bandera."},
		{Text: "Su definitiva levanta paredes alrededor tuyo: de ahí se sale con destello o un dash, caminando no."},
	},
	"nunu": {
		{Text: "Su bola de nieve crece y acelera mientras rueda, y te tira por el aire: si lo ves agarrar velocidad de lejos, movete ya."},
		{Text: "Su definitiva es un canal largo y todo el daño llega al final: tenés todo ese tiempo para salir del círculo o para interrumpirlo."},
	},

	// Top: los duelistas, donde una decisión mala cuesta el carril entero.
	"fiora": {
		{Text: "Su W bloquea todo mientras dura, y si bloquea un aturdimiento te aturde a vos: cuando la ves levantar la espada, guardate la habilidad importante."},
		{Text: "Su definitiva le marca cuatro puntos alrededor tuyo: quedarte quieto se los regala. Moverse y girar es lo único que la frena."},
	},
	"camille": {
		{Text: "Su E rebota en una pared y te tira por el aire: pegada a las paredes es cuando más fuerte es, a campo abierto no tiene cómo entrar."},
		{Text: "Su definitiva te encierra a solas con ella y de ahí no se sale ni caminando ni con destello: lo que te salva es que lleguen los tuyos."},
	},
	"irelia": {
		{On: []Relation{RelLane, RelLaner}, Text: "Su Q se reinicia con cada cosa que mata: con la ola de minions baja llega hasta vos encadenando saltos. No la dejes con minions heridos cerca."},
		{Text: "Su E son dos cuchillas y el aturdimiento está donde se cruzan, no donde las tira: salí del medio, no de la línea."},
	},
	"mordekaiser": {
		{Text: "Su definitiva te lleva a un 1v1 aparte varios segundos: ahí adentro nadie te puede ayudar, así que la pelea se decide antes de que la tire."},
		{Text: "Su E te arrastra hacia él: estar lejos del grupo no alcanza si seguís dentro del rango."},
	},
	"sett": {
		{Text: "Su W devuelve el daño que le hiciste: cuanto más le pegaste, más fuerte pega él. Después de un cambio largo, salí del cono."},
		{Text: "Su E los junta a los dos que tenga a los costados y ahí sí aturde: si están todos de un lado solo los ralentiza. No lo rodeen."},
	},
	"riven": {
		{Text: "Su Q son tres golpes y el tercero empuja: después de ese tercero le queda un hueco, y ese es el momento de responder."},
		{Text: "Su definitiva le agranda la espada y le suma un corte a distancia: con el arma prendida su alcance ya no es el que venías midiendo."},
	},
	"nasus": {
		{On: []Relation{RelLane, RelLaner}, Text: "Su Q se hace más fuerte con cada minion que remata con ella y eso no se revierte: negarle minions temprano vale más que matarlo."},
		{Text: "Su W te deja casi sin velocidad de ataque ni de movimiento: con eso encima no se huye caminando, hay que tener destello o un dash listo."},
	},
	"tryndamere": {
		{Text: "Su definitiva lo deja sin poder morir unos segundos: pegarle ahí es tiempo perdido. Lo que sirve es alejarse o frenarlo hasta que se le pase."},
		{Text: "Su barra de furia es su probabilidad de crítico: llena, cada golpe pega el doble. Mirá la barra antes de cambiarle golpes."},
	},

	// Bot y support: el 2v2 donde se decide la media hora siguiente.
	"missfortune": {
		{On: []Relation{RelLane, RelPartner}, Text: "Su Q pega al que está adelante y después al que tenga detrás: no te pares en línea atrás de un minion ni de tu support."},
		{Text: "Su definitiva es un canal en cono: cualquier control de masas la corta, y salir de costado también. Correr para atrás es lo único que no sirve."},
	},
	"lucian": {
		{Text: "Cada habilidad que usa le potencia el ataque siguiente a dos disparos: el daño está en los golpes de entre medio, no en el combo."},
		{On: []Relation{RelLane, RelPartner}, Text: "Si su support te inmoviliza se le potencia todo: lo peligroso es el 2v2, él solo no tiene con qué matarte."},
	},
	"samira": {
		{Text: "Su W destruye los proyectiles a su alrededor: tirarle habilidades de lejos mientras gira la espada es regalarlas."},
		{Text: "Su definitiva necesita el combo al máximo y estar encima tuyo: no la dejes encadenar golpes, y si ya la prendió, salí del círculo."},
	},
	"xayah": {
		{Text: "Las plumas que quedan en el piso son el peligro: su E las llama de vuelta e inmoviliza a quien esté en el camino. No camines por donde tiró todo."},
		{Text: "Su definitiva la levanta y la vuelve imposible de atacar unos instantes: lo que le tires ahí se pierde."},
	},
	"tristana": {
		{On: []Relation{RelLane, RelPartner}, Text: "Su alcance crece con cada nivel: la distancia donde estabas seguro deja de serlo sola, sin que ella haga nada."},
		{Text: "Su combo es salto, bomba y empujón, y la bomba explota sola a los pocos segundos: si te la puso, alejate de los tuyos."},
	},
	"janna": {
		{Text: "Su definitiva empuja a todos hacia afuera y cura: deshace el inicio de tu equipo. Entren con alguien que la pueda interrumpir."},
		{Text: "Su Q se carga guardada: cuanto más la tiene, más lejos llega y más alto te tira. Si la ves cargando, no le camines de frente."},
	},
	"zyra": {
		{Text: "Las semillas en el piso son el aviso: una habilidad suya cerca de una semilla la convierte en planta. Pisarlas las mata."},
		{Text: "Su definitiva primero empuja y recién al final los tira por el aire: entre una cosa y la otra hay unos segundos para salir."},
	},
	"bard": {
		{Text: "Su Q aturde solo si te empuja contra una pared o contra otro de los tuyos: parado a campo abierto, solo te ralentiza."},
		{Text: "Su definitiva congela todo lo que toca, también a los tuyos: si cae sobre tu equipo no es para salvarte. Salí del círculo o esperá a que pase."},
	},
}
