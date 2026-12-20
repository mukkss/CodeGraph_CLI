package demo

import java.util.*

class App(val name: String) {
    fun start() {
        println("App $name starting")
        process()
    }

    private fun process() {
        // processing
    }
}

object Config {
    val version = "1.0"
}

fun main() {
    val app = App("Test")
    app.start()
}
