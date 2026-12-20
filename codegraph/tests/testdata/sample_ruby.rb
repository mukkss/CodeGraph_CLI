require 'json'

module Utils
  class Logger
    def initialize(level)
      @level = level
    end

    def log(msg)
      puts "[#{@level}] #{msg}"
      format(msg)
    end

    def format(msg)
      msg.to_s.upcase
    end
  end
end

logger = Utils::Logger.new("INFO")
logger.log("Hello")
