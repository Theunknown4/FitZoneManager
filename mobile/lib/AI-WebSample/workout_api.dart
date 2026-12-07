import 'dart:convert';

import 'package:http/http.dart' as http;
import 'package:fit_zone_manager/AI-WebSample/workout.dart';

class WorkoutApi {
  static const _baseUrl = 'https://jsonplaceholder.typicode.com';

  Future<List<Workout>> getWorkouts() async {
    final response = await http.get(Uri.parse('$_baseUrl/posts?_limit=6'));
    if (response.statusCode != 200) {
      throw Exception('Could not load workouts (${response.statusCode})');
    }
    return (jsonDecode(response.body) as List<dynamic>)
        .map((item) => Workout.fromJson(item as Map<String, dynamic>))
        .toList();
  }

  Future<Workout> createWorkout({
    required String title,
    required String notes,
  }) async {
    final response = await http.post(
      Uri.parse('$_baseUrl/posts'),
      headers: {'Content-Type': 'application/json; charset=UTF-8'},
      body: jsonEncode({'title': title, 'body': notes, 'userId': 1}),
    );
    if (response.statusCode != 201) {
      throw Exception('Could not save workout (${response.statusCode})');
    }
    return Workout.fromJson(jsonDecode(response.body) as Map<String, dynamic>);
  }
}
