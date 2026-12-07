class Workout {
  const Workout({required this.id, required this.title, required this.body});
  final int id;
  final String title;
  final String body;
  factory Workout.fromJson(Map<String, dynamic> json) => Workout(
    id: json['id'] as int,
    title: json['title'] as String,
    body: json['body'] as String,
  );
}
