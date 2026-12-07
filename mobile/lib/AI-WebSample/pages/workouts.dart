import 'package:material_ui/material_ui.dart';
import 'package:fit_zone_manager/AI-WebSample/workout.dart';
import 'package:fit_zone_manager/AI-WebSample/workout_api.dart';

class WorkoutsPage extends StatefulWidget {
  const WorkoutsPage({super.key});
  @override
  State<WorkoutsPage> createState() => _WorkoutsPageState();
}

class _WorkoutsPageState extends State<WorkoutsPage> {
  final _api = WorkoutApi();
  late Future<List<Workout>> _workouts = _api.getWorkouts();
  Future<void> _refresh() async {
    setState(() => _workouts = _api.getWorkouts());
    await _workouts;
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<List<Workout>>(
    future: _workouts,
    builder: (context, snapshot) {
      if (snapshot.connectionState == ConnectionState.waiting) {
        return const Center(child: CircularProgressIndicator());
      }
      if (snapshot.hasError) {
        return Center(
          child: Padding(
            padding: const EdgeInsets.all(24),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              children: [
                const Icon(Icons.cloud_off, size: 48),
                const SizedBox(height: 12),
                Text(
                  'Unable to load workouts.\n${snapshot.error}',
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 12),
                FilledButton.icon(
                  onPressed: _refresh,
                  icon: const Icon(Icons.refresh),
                  label: const Text('Try again'),
                ),
              ],
            ),
          ),
        );
      }
      final workouts = snapshot.data ?? [];
      return RefreshIndicator(
        onRefresh: _refresh,
        child: ListView.separated(
          padding: const EdgeInsets.all(16),
          itemCount: workouts.length,
          separatorBuilder: (_, _) => const SizedBox(height: 8),
          itemBuilder: (context, index) {
            final workout = workouts[index];
            return Card(
              child: ListTile(
                leading: CircleAvatar(child: Text('${workout.id}')),
                title: Text(
                  workout.title,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                ),
                subtitle: Text(
                  workout.body,
                  maxLines: 2,
                  overflow: TextOverflow.ellipsis,
                ),
              ),
            );
          },
        ),
      );
    },
  );
}
