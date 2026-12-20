using System;

namespace Demo {
    public class Service {
        private string name;

        public Service(string name) {
            this.name = name;
        }

        public void Run() {
            Console.WriteLine("Running " + name);
            Log();
        }

        private void Log() {
            // logging
        }
    }

    public interface IRepository {
        void Save();
    }
}
