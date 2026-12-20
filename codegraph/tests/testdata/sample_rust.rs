struct Point {
    x: i32,
    y: i32,
}

impl Point {
    fn new(x: i32, y: i32) -> Point {
        Point { x, y }
    }

    fn distance(&self) -> f32 {
        println!("calculating distance");
        self.helper()
    }

    fn helper(&self) -> f32 {
        0.0
    }
}

fn main() {
    let p = Point::new(1, 2);
    p.distance();
}
